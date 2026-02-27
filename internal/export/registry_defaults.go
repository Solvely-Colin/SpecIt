package export

func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(NewAgentsExporter())
	r.Register(NewClaudeExporter())
	r.Register(NewCursorExporter())
	return r
}
