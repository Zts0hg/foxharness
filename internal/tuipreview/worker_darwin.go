package tuipreview

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"syscall"
)

/*
terminalWorker takes descriptors only from its supervisor. EOF on the input pipe
also cancels the preview if the owner disappears during a build.
*/
func terminalWorker(parent context.Context) error {
	input := os.NewFile(3, "preview-input")
	output := os.NewFile(4, "preview-output")
	for _, f := range []*os.File{input, output} {
		info, err := f.Stat()
		if err != nil || info.Mode()&os.ModeNamedPipe == 0 {
			return errors.New("missing preview owner")
		}
		defer f.Close()
		syscall.CloseOnExec(int(f.Fd()))
	}
	updates := bufio.NewScanner(input)
	if !updates.Scan() {
		return errors.Join(errors.New("missing preview launch"), updates.Err())
	}
	var start resume
	if err := json.Unmarshal(updates.Bytes(), &start); err != nil {
		return err
	}
	next, err := showTerminal(parent, start, updates)
	if err != nil || next.Revision == "" {
		return err
	}
	return json.NewEncoder(output).Encode(next)
}
