package export

func DefaultRegistry() *Registry {
	r := NewRegistry()
	for _, exporter := range NewPlanningExporters() {
		r.Register(exporter)
	}
	return r
}
