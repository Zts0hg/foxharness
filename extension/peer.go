package extension

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

/* frame represents one strictly shaped JSON-RPC object. */
type frame struct {
	/* JSONRPC identifies the supported JSON-RPC protocol version. */
	JSONRPC string `json:"jsonrpc"`
	/* ID correlates requests and responses; notifications omit it. */
	ID string `json:"id,omitempty"`
	/* Method selects a request or notification handler. */
	Method string `json:"method,omitempty"`
	/* Params contains the method-specific request payload. */
	Params json.RawMessage `json:"params,omitempty"`
	/* Result contains a successful response payload. */
	Result json.RawMessage `json:"result,omitempty"`
	/* Error contains a failed response and excludes Result. */
	Error *RPCError `json:"error,omitempty"`
}

/* peer owns framed dispatch, independent pending calls and one serialized writer. */
type peer struct {
	ctx          context.Context
	cancel       context.CancelFunc
	input        io.ReadCloser
	output       io.WriteCloser
	writeMu      sync.Mutex
	mu           sync.Mutex
	next         uint64
	remoteNext   uint64
	prefix       string
	remotePrefix string
	pending      map[string]chan frame
	retired      map[string]bool
	retiredOrder []string
	err          error
	once         sync.Once
	done         chan struct{}
	handle       func(frame)
}

/* newPeer binds transport lifetime without starting reads before handlers exist. */
func newPeer(ctx context.Context, input io.ReadCloser, output io.WriteCloser, prefix string) *peer {
	child, cancel := context.WithCancel(ctx)
	remote := "h:"
	if prefix == "h:" {
		remote = "w:"
	}
	return &peer{ctx: child, cancel: cancel, input: input, output: output, prefix: prefix, remotePrefix: remote, pending: map[string]chan frame{}, retired: map[string]bool{}, done: make(chan struct{})}
}

/* start services incoming calls independently from blocked workflow handlers. */
func (p *peer) start() { go func() { <-p.ctx.Done(); p.stop(p.ctx.Err()) }(); go p.readLoop() }

/* stop fails every pending wait and closes both protocol directions exactly once. */
func (p *peer) stop(err error) {
	p.once.Do(func() {
		if err == nil {
			err = io.EOF
		}
		p.mu.Lock()
		p.err = err
		p.mu.Unlock()
		p.cancel()
		p.input.Close()
		p.output.Close()
		close(p.done)
	})
}

/* failure returns the transport's terminal cause after shutdown. */
func (p *peer) failure() error { p.mu.Lock(); defer p.mu.Unlock(); return p.err }

/* readFrame requires a newline and bounds allocation before accepting a frame. */
func readFrame(reader *bufio.Reader) ([]byte, error) {
	var data []byte
	for {
		part, err := reader.ReadSlice('\n')
		if len(data)+len(part) > MaxFrameBytes+1 {
			return nil, fmt.Errorf("JSON-RPC frame exceeds %d bytes", MaxFrameBytes)
		}
		data = append(data, part...)
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil {
			if len(data) > 0 {
				return nil, fmt.Errorf("unterminated JSON-RPC frame")
			}
			return nil, err
		}
		return data[:len(data)-1], nil
	}
}

/* decodeStrict rejects extra values and fields at a protocol boundary. */
func decodeStrict(raw []byte, value any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(value); err != nil {
		return err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one JSON value")
	}
	return nil
}

/* readLoop correlates responses synchronously and admits handlers without waiting. */
func (p *peer) readLoop() {
	reader := bufio.NewReader(p.input)
	for {
		raw, err := readFrame(reader)
		if err != nil {
			p.stop(err)
			return
		}
		var f frame
		if err := decodeStrict(raw, &f); err != nil || f.JSONRPC != "2.0" {
			p.stop(fmt.Errorf("invalid JSON-RPC frame"))
			return
		}
		if f.Method != "" {
			if f.Result != nil || f.Error != nil {
				p.stop(fmt.Errorf("request contains response fields"))
				return
			}
			if f.ID != "" {
				n, err := strconv.ParseUint(strings.TrimPrefix(f.ID, p.remotePrefix), 10, 64)
				if !strings.HasPrefix(f.ID, p.remotePrefix) || err != nil || n <= p.remoteNext {
					p.stop(fmt.Errorf("invalid or repeated request identity"))
					return
				}
				p.remoteNext = n
			}
			p.handle(f)
			continue
		}
		if f.ID == "" || f.Params != nil || (f.Result == nil) == (f.Error == nil) {
			p.stop(fmt.Errorf("invalid JSON-RPC response shape"))
			return
		}
		p.mu.Lock()
		pending, ok := p.pending[f.ID]
		if ok {
			delete(p.pending, f.ID)
		}
		retired := p.retired[f.ID]
		if retired {
			delete(p.retired, f.ID)
		}
		p.mu.Unlock()
		if ok {
			pending <- f
		} else if !retired {
			p.stop(fmt.Errorf("unknown or duplicate response identity"))
			return
		}
	}
}

/* marshalWire keeps HTML characters in bounded JSON values literal at every framing layer. */
func marshalWire(value any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}), nil
}

/* writeLocked writes a complete bounded frame while the direction mutex is held. */
func (p *peer) writeLocked(f frame) error {
	if err := p.ctx.Err(); err != nil {
		return err
	}
	f.JSONRPC = "2.0"
	raw, err := marshalWire(f)
	if err != nil {
		return err
	}
	if len(raw) > MaxFrameBytes {
		return fmt.Errorf("JSON-RPC frame exceeds %d bytes", MaxFrameBytes)
	}
	data := append(raw, '\n')
	n, err := p.output.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err != nil {
		p.stop(err)
	}
	return err
}

/*
guardWrite permits an in-flight write to finish for 100ms after cancellation.
The peer may have already consumed the frame before Write returns; immediately
closing on cancellation would corrupt a healthy connection at that boundary.
Only a write still blocked after the grace period terminates the transport.
*/
func (p *peer) guardWrite(ctx context.Context) func() {
	finished := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		timer := time.NewTimer(100 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-finished:
			return
		case <-timer.C:
		}
		select {
		case <-finished:
			return
		default:
			p.stop(ctx.Err())
		}
	})
	return func() { close(finished); stop() }
}

/* notify sends a serialized notification without creating response authority. */
func (p *peer) notify(ctx context.Context, method string, params any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw, err := marshalWire(params)
	if err != nil {
		return err
	}
	stop := p.guardWrite(ctx)
	defer stop()
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.Join(p.writeLocked(frame{Method: method, Params: raw}), ctx.Err())
}

/* call assigns request identities in write order and retires cancelled waits. */
func (p *peer) call(ctx context.Context, method string, params any) (frame, error) {
	return p.callWithCancellation(ctx, method, params, nil)
}

/* callWithCancellation propagates cancellation using the identity actually sent on the wire. */
func (p *peer) callWithCancellation(ctx context.Context, method string, params any, cancelled func(string) error) (result frame, resultErr error) {
	if err := ctx.Err(); err != nil {
		return frame{}, err
	}
	raw, err := marshalWire(params)
	if err != nil {
		return frame{}, err
	}
	response := make(chan frame, 1)
	stopWrite := p.guardWrite(ctx)
	p.writeMu.Lock()
	if err := ctx.Err(); err != nil {
		p.writeMu.Unlock()
		stopWrite()
		return frame{}, err
	}
	p.mu.Lock()
	p.next++
	id := p.prefix + strconv.FormatUint(p.next, 10)
	p.pending[id] = response
	p.mu.Unlock()
	err = p.writeLocked(frame{ID: id, Method: method, Params: raw})
	p.writeMu.Unlock()
	stopWrite()
	defer func() {
		if ctx.Err() != nil && cancelled != nil {
			resultErr = errors.Join(resultErr, ctx.Err(), cancelled(id))
		}
	}()
	if err != nil {
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
		return frame{}, errors.Join(err, ctx.Err())
	}
	if err := ctx.Err(); err != nil {
		p.retire(id)
		return frame{}, err
	}
	select {
	case f := <-response:
		if f.Error != nil {
			return f, f.Error
		}
		return f, nil
	case <-ctx.Done():
		p.retire(id)
		return frame{}, ctx.Err()
	case <-p.done:
		return frame{}, p.failure()
	}
}

/* retire ignores one known late cancelled response within a bounded 4096-ID window. */
func (p *peer) retire(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.pending[id]; !ok {
		return
	}
	delete(p.pending, id)
	p.retired[id] = true
	p.retiredOrder = append(p.retiredOrder, id)
	if len(p.retiredOrder) > 4096 {
		delete(p.retired, p.retiredOrder[0])
		p.retiredOrder = p.retiredOrder[1:]
	}
}

/* respond preserves partial evidence only in error.data, never beside result. */
func (p *peer) respond(id string, value any, err error, partial PartialOutcome) {
	f := frame{ID: id}
	if err != nil {
		var failure *RPCError
		if errors.As(err, &failure) {
			copy := *failure
			if partial.Run != nil {
				copy.Data.Run = partial.Run
			}
			if partial.Tool != nil {
				copy.Data.Tool = partial.Tool
			}
			if partial.Output != nil {
				copy.Data.Output = partial.Output
			}
			if partial.Failure != nil {
				copy.Data.Failure = partial.Failure
			}
			f.Error = &copy
		} else {
			f.Error = &RPCError{Code: -32000, Message: err.Error(), Data: partial}
		}
	} else {
		raw, marshalErr := marshalWire(value)
		if marshalErr != nil {
			f.Error = &RPCError{Code: -32603, Message: "invalid handler output"}
		} else {
			f.Result = raw
		}
	}
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if err := p.writeLocked(f); err != nil {
		p.stop(err)
	}
}
