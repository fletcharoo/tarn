package shared

import (
	"errors"
	"fmt"
)

type Position struct {
	Path   string
	Line   int
	Column int
}

func (p Position) SourcePosition() Position {
	return p
}

func (p Position) String() string {
	if p.Path == "" {
		return fmt.Sprintf("%d:%d", p.Line, p.Column)
	}

	return fmt.Sprintf("%s:%d:%d", p.Path, p.Line, p.Column)
}

type PositionError struct {
	Position Position
	Err      error
}

func (e PositionError) Error() string {
	return e.Err.Error()
}

func (e PositionError) Unwrap() error {
	return e.Err
}

func AtPosition(err error, position Position) error {
	var positioned PositionError
	if err == nil || position.Line == 0 || errors.As(err, &positioned) {
		return err
	}

	return PositionError{Position: position, Err: err}
}

func LocateError(err error, path string) error {
	if err == nil {
		return nil
	}

	var positioned PositionError
	if errors.As(err, &positioned) {
		return fmt.Errorf("%s: %w", positioned.Position, err)
	}

	if path == "" {
		return err
	}

	return fmt.Errorf("%s: %w", path, err)
}
