package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func runNew(projectName string) error {
	if projectName == "" {
		return fmt.Errorf("project name is required")
	}

	if _, err := os.Stat(projectName); err == nil {
		return fmt.Errorf("directory %q already exists", projectName)
	}

	templateDir := filepath.Join("..", "..", "templates", "starter")
	if _, err := os.Stat(templateDir); os.IsNotExist(err) {
		return fmt.Errorf("template directory not found at %s", templateDir)
	}

	fmt.Printf("Creating new project: %s\n", projectName)
	if err := copyDir(templateDir, projectName); err != nil {
		return fmt.Errorf("copying template: %w", err)
	}

	fmt.Printf("Project created at %s\n", projectName)
	fmt.Println("\nNext steps:")
	fmt.Printf("  cd %s\n", projectName)
	fmt.Println("  cp .env.example .env   # fill in your API keys")
	fmt.Println("  make dev               # start development server")
	return nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)

		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	info, err := srcFile.Stat()
	if err != nil {
		return err
	}
	return dstFile.Chmod(info.Mode())
}

func isHidden(name string) bool {
	return strings.HasPrefix(name, ".")
}
