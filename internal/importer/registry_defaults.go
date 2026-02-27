package importer

func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(NewAgentsImporter())
	r.Register(NewClaudeImporter())
	r.Register(NewCursorImporter())
	r.Register(NewWindsurfImporter())
	r.Register(NewClineImporter())
	r.Register(NewCopilotImporter())
	return r
}
