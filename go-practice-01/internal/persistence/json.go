package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{NextID: 1}, nil
	}
	if err != nil {
		return tasks.State{}, fmt.Errorf("ошибка чтения: %w", err)
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var state tasks.State
	if err := dec.Decode(&state); err != nil {
		return tasks.State{}, fmt.Errorf("статус файла: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return tasks.State{}, errors.New("статус файла: лишний файл json")
		}
		return tasks.State{}, fmt.Errorf("статус файла: %w", err)
	}

	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("статус значений: %w", err)
	}

	return state, nil
}

func Save(path string, state tasks.State) error {
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return fmt.Errorf("статус значений: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("статус файла: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, ".tasks-*.tmp")
	if err != nil {
		return fmt.Errorf("Файл: %w", err)
	}
	tmpName := tmpFile.Name()

	defer func() {
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("Файл: %w", err)
	}

	if err = tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("Файл: %w", err)
	}

	if err = tmpFile.Close(); err != nil {
		return fmt.Errorf("Файл: %w", err)
	}

	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("Файл: %w", err)
	}

	return nil
}
