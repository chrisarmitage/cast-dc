package scaffold

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type Config struct {
	ProjectName string
}

func Run(templateFS embed.FS, targetDir string, cfg Config) error {
	return fs.WalkDir(templateFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Compute destination path by stripping the "templates/" prefix
		rel, _ := filepath.Rel("templates", path)
		dest := filepath.Join(targetDir, rel)

		if d.IsDir() {
			return os.MkdirAll(dest, 0755)
		}

		// Read template source
		src, err := templateFS.ReadFile(path)
		if err != nil {
			return err
		}

		// Strip the .tmpl extension from the destination file name
		dest = strings.TrimSuffix(dest, ".tmpl")

		// Parse and execute the template
		tmpl, err := template.New(path).Parse(string(src))
		if err != nil {
			return err
		}

		destFile, err := os.Create(dest)
		if err != nil {
			return err
		}
		defer destFile.Close()

		return tmpl.Execute(destFile, cfg)
	})
}
