package export

func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(NewAgentsExporter())
	r.Register(NewClaudeExporter())
	r.Register(NewCursorExporter())
	r.Register(NewWindsurfExporter())
	r.Register(NewClineExporter())
	r.Register(NewCopilotExporter())
	for _, exporter := range NewPlanningExporters() {
		r.Register(exporter)
	}
	return r
}
