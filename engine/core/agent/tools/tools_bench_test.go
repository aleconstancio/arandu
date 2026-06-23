package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkGlobTool_Simple(b *testing.B) {
	tool := NewGlobTool()
	params := []byte(`{"pattern": "*.go", "path": "."}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.Run(context.Background(), params)
	}
}

func BenchmarkGlobTool_Recursive(b *testing.B) {
	tool := NewGlobTool()
	params := []byte(`{"pattern": "**/*.go", "path": "."}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.Run(context.Background(), params)
	}
}

func BenchmarkGrepTool_SmallFile(b *testing.B) {
	dir := b.TempDir()
	content := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}\n"
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(content), 0644)

	tool := &GrepTool{}
	params := []byte(`{"pattern": "func", "path": "` + dir + `"}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.Run(context.Background(), params)
	}
}

func BenchmarkGrepTool_MediumFile(b *testing.B) {
	dir := b.TempDir()
	content := ""
	for i := 0; i < 1000; i++ {
		content += "line of code with function definition\n"
	}
	os.WriteFile(filepath.Join(dir, "medium.go"), []byte(content), 0644)

	tool := &GrepTool{}
	params := []byte(`{"pattern": "function", "path": "` + dir + `"}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.Run(context.Background(), params)
	}
}

func BenchmarkGrepTool_WithInclude(b *testing.B) {
	dir := b.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package main\nfunc A() {}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("not go code\nfunc B() {}\n"), 0644)

	tool := &GrepTool{}
	params := []byte(`{"pattern": "func", "path": "` + dir + `", "include": "*.go"}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.Run(context.Background(), params)
	}
}

func BenchmarkGlobTool_TempDir(b *testing.B) {
	dir := b.TempDir()
	for i := 0; i < 50; i++ {
		os.WriteFile(filepath.Join(dir, "file"+string(rune('a'+i%26))+".txt"), []byte("content"), 0644)
	}

	tool := NewGlobTool()
	params := []byte(`{"pattern": "*.txt", "path": "` + dir + `"}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.Run(context.Background(), params)
	}
}
