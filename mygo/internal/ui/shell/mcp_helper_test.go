package shell_test

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/app/mcpserver"
	"github.com/qier222/YesPlayMusic/mygo/internal/mcp"
)

// fakeMCP is kept only because the test window still carries an MCP field.
// The feature itself is no longer part of the app.
type fakeMCP struct {
	applied []mcp.Config
	saved   []mcp.Config
	err     error
	counts  [2]int
	svc     *mcpserver.Service
}

func (f *fakeMCP) Apply(c mcp.Config) { f.applied = append(f.applied, c) }
func (f *fakeMCP) Running() bool {
	return f.err == nil && len(f.applied) > 0 && f.applied[len(f.applied)-1].Enabled
}
func (f *fakeMCP) Err() error       { return f.err }
func (f *fakeMCP) Sessions() int    { return 1 }
func (f *fakeMCP) last() mcp.Config { return f.saved[len(f.saved)-1] }

func (f *fakeMCP) service() *mcpserver.Service {
	f.counts = [2]int{7, 15}
	f.svc = mcpserver.New(mcp.Defaults(), f, func(c mcp.Config) { f.saved = append(f.saved, c) },
		func(c mcp.Config) (int, int) { return f.counts[0], f.counts[1] })
	return f.svc
}
