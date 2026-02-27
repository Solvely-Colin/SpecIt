package detect

import (
	"path/filepath"
	"sort"
	"strings"
)

func detectDatabases(root string, files []string) []string {
	detected := make(map[string]struct{})

	for _, rel := range files {
		lowerRel := strings.ToLower(rel)
		baseLower := strings.ToLower(filepath.Base(rel))

		if lowerRel == "prisma/schema.prisma" {
			content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
			if err == nil {
				detectDatabaseKeywords(strings.ToLower(content), detected)
			}
		}

		if strings.HasPrefix(lowerRel, "db/migrate/") {
			addDatabase(detected, "PostgreSQL")
		}

		if strings.HasPrefix(baseLower, "drizzle.config.") {
			content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
			if err == nil {
				detectDatabaseKeywords(strings.ToLower(content), detected)
			}
		}

		if shouldScanDatabaseFile(baseLower, lowerRel) {
			content, err := readLimitedFile(filepath.Join(root, rel), maxConfigReadBytes)
			if err != nil {
				continue
			}
			detectDatabaseKeywords(strings.ToLower(content), detected)
		}
	}

	databases := make([]string, 0, len(detected))
	for db := range detected {
		databases = append(databases, db)
	}

	sort.Strings(databases)
	return databases
}

func shouldScanDatabaseFile(baseLower, lowerRel string) bool {
	if strings.HasPrefix(baseLower, ".env") {
		return true
	}

	switch baseLower {
	case "docker-compose.yml", "docker-compose.yaml", "package.json", "go.mod", "cargo.toml", "requirements.txt", "pyproject.toml", "gemfile", "database.yml", "application.yml", "application.yaml", "settings.py":
		return true
	}

	if strings.HasSuffix(baseLower, ".env") {
		return true
	}

	if strings.Contains(lowerRel, "/config/") && (strings.HasSuffix(baseLower, ".yaml") || strings.HasSuffix(baseLower, ".yml") || strings.HasSuffix(baseLower, ".toml") || strings.HasSuffix(baseLower, ".json")) {
		return true
	}

	if strings.HasPrefix(lowerRel, "app/models/") && strings.HasSuffix(baseLower, ".rb") {
		return true
	}

	return false
}

func detectDatabaseKeywords(content string, detected map[string]struct{}) {
	keywordMap := map[string]string{
		"postgresql": "PostgreSQL",
		"postgres":   "PostgreSQL",
		"pgvector":   "PostgreSQL",
		"mysql":      "MySQL",
		"mariadb":    "MySQL",
		"sqlite":     "SQLite",
		"mongodb":    "MongoDB",
		"mongo":      "MongoDB",
		"redis":      "Redis",
		"supabase":   "Supabase",
		"firebase":   "Firebase",
		"dynamodb":   "DynamoDB",
		"cassandra":  "Cassandra",
	}

	for keyword, dbName := range keywordMap {
		if strings.Contains(content, keyword) {
			addDatabase(detected, dbName)
		}
	}

	if strings.Contains(content, "sqlalchemy") {
		addDatabase(detected, "PostgreSQL")
	}

	if strings.Contains(content, "activerecord") {
		addDatabase(detected, "PostgreSQL")
	}
}

func addDatabase(detected map[string]struct{}, name string) {
	detected[name] = struct{}{}
}
