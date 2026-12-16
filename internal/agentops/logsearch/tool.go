/* Package logsearch implements the AgentOps-owned read-only log evidence capability. */
package logsearch

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Zts0hg/foxharness/internal/privatefile"
	"github.com/Zts0hg/foxharness/internal/schema"
	"github.com/Zts0hg/foxharness/internal/toolpolicy"
)

/* Tool searches configured local service logs without permitting path escape. */
type Tool struct {
	logDir  string
	openLog func(string) (io.ReadCloser, error)
}

/* MaxLineBytes is the scanner ceiling retained by the AgentOps capability contract. */
const MaxLineBytes = 1 << 20

/* New creates a Tool rooted at logDir. */
func New(logDir string) *Tool {
	return &Tool{logDir: logDir}
}

/* Name returns the model-visible capability name. */
func (t *Tool) Name() string {
	return "log_search"
}

/* ParallelSafe reports that bounded read-only log searches may overlap. */
func (t *Tool) ParallelSafe() bool {
	return true
}

/* Definition returns the existing AgentOps log-search schema. */
func (t *Tool) Definition() schema.ToolDefinition {
	return schema.ToolDefinition{
		Name:        t.Name(),
		Description: "只读搜索指定服务的本地日志文件。用于 AgentOps 日志分布，不允许修改任何资源。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"service": map[string]interface{}{
					"type":        "string",
					"description": "服务名，例如 payment",
				},
				"query": map[string]interface{}{
					"type":        "string",
					"description": "要搜索的关键词，例如 ERROR 或 timeout",
				},
				"limit": map[string]interface{}{
					"type":        "integer",
					"description": "最多返回多少行，默认50",
				},
			},
			"required": []string{"service", "query"},
		},
	}
}

type arguments struct {
	Service string `json:"service"`
	Query   string `json:"query"`
	Limit   int    `json:"limit"`
}

/* AssessPermission classifies valid searches as bounded read-only observation. */
func (t *Tool) AssessPermission(_ toolpolicy.Context, raw json.RawMessage) (toolpolicy.Assessment, error) {
	var args arguments
	if err := json.Unmarshal(raw, &args); err != nil || strings.TrimSpace(args.Service) == "" || strings.TrimSpace(args.Query) == "" {
		return toolpolicy.Assessment{
			Behavior: toolpolicy.BehaviorHumanOnly,
			Action:   t.Name(),
			Effects:  []toolpolicy.Effect{toolpolicy.EffectUnknown},
			Scope:    toolpolicy.ScopeUnknown,
			RiskHint: toolpolicy.RiskHigh,
			Reason:   "invalid or missing log search arguments",
		}, nil
	}
	if !validServiceName(args.Service) {
		return toolpolicy.Assessment{
			Behavior: toolpolicy.BehaviorHumanOnly,
			Action:   t.Name() + " " + args.Service,
			Effects:  []toolpolicy.Effect{toolpolicy.EffectUnknown},
			Scope:    toolpolicy.ScopeUnknown,
			RiskHint: toolpolicy.RiskHigh,
			Reason:   "invalid log service name",
		}, nil
	}
	return toolpolicy.Assessment{
		Behavior: toolpolicy.BehaviorFastAllow,
		Action:   t.Name() + " " + args.Service,
		Effects:  []toolpolicy.Effect{toolpolicy.EffectObserve},
		Scope:    toolpolicy.ScopeWorkspace,
		ReadOnly: true,
		RiskHint: toolpolicy.RiskLow,
		Reason:   "read-only configured log search",
		Target:   args.Service,
	}, nil
}

/* Execute reads matching lines in source order within the configured bounds. */
func (t *Tool) Execute(ctx context.Context, raw json.RawMessage) (string, error) {
	var args arguments
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", err
	}
	if args.Service == "" || args.Query == "" {
		return "", fmt.Errorf("service 和 query 不能为空")
	}
	if !validServiceName(args.Service) {
		return "", fmt.Errorf("service 名称非法")
	}
	if args.Limit <= 0 || args.Limit > 200 {
		args.Limit = 50
	}

	reader, err := t.open(args.Service + ".log")
	if err != nil {
		return "", fmt.Errorf("读取日志失败: %w", err)
	}
	defer reader.Close()

	var matched []string
	query := strings.ToLower(args.Query)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), MaxLineBytes)
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		if strings.Contains(strings.ToLower(line), query) {
			if privatefile.ContainsStore(line) {
				return "", privatefile.ErrPrivate
			}
			matched = append(matched, line)
			if len(matched) >= args.Limit {
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("读取日志失败: %w", err)
	}
	if len(matched) == 0 {
		return "没有匹配日志。", nil
	}
	return strings.Join(matched, "\n"), nil
}

func validServiceName(service string) bool {
	if service == "." || service == ".." {
		return false
	}
	return !strings.ContainsAny(service, `/\`)
}

func (t *Tool) open(name string) (io.ReadCloser, error) {
	if t.openLog != nil {
		return t.openLog(name)
	}
	root, err := os.OpenRoot(t.logDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("log target is not a regular file")
	}
	if privatefile.ProtectedHandle(file.Name(), info) {
		file.Close()
		return nil, privatefile.ErrPrivate
	}
	return file, nil
}
