package validate

func DefaultEngine() *Engine {
	engine := NewEngine()
	engine.AddRule(LanguageMismatchRule{})
	engine.AddRule(FileExtensionRule{})
	engine.AddRule(MaxFileLengthRule{})
	engine.AddRule(ConstraintNeverRule{})
	engine.AddRule(ConstraintAlwaysRule{})
	engine.AddRule(DatabaseMismatchRule{})
	return engine
}
