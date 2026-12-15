package lsp

import (
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type LSPPosition struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type LSPRange struct {
	Start LSPPosition `json:"start"`
	End   LSPPosition `json:"end"`
}

type LSPLocation struct {
	URI   string   `json:"uri"`
	Range LSPRange `json:"range"`
}

type sourceIndex struct {
	runes      []rune
	lineStarts []int
	lineEnds   []int
}

func newSourceIndex(text string) *sourceIndex {
	runes := []rune(text)
	lineStarts := []int{0}
	lineEnds := []int{}
	for i, r := range runes {
		if r == '\n' {
			end := i
			if end > lineStarts[len(lineStarts)-1] && runes[end-1] == '\r' {
				end--
			}
			lineEnds = append(lineEnds, end)
			lineStarts = append(lineStarts, i+1)
		}
	}
	lastStart := lineStarts[len(lineStarts)-1]
	lastEnd := len(runes)
	if lastEnd > lastStart && runes[lastEnd-1] == '\r' {
		lastEnd--
	}
	lineEnds = append(lineEnds, lastEnd)
	return &sourceIndex{runes: runes, lineStarts: lineStarts, lineEnds: lineEnds}
}

func (s *sourceIndex) lineOf(offset int) int {
	if offset < 0 {
		return 0
	}
	if offset > len(s.runes) {
		offset = len(s.runes)
	}
	line := 0
	for line+1 < len(s.lineStarts) && s.lineStarts[line+1] <= offset {
		line++
	}
	return line
}

func (s *sourceIndex) offsetToLSP(offset int) LSPPosition {
	line := s.lineOf(offset)
	start := s.lineStarts[line]
	end := s.lineEnds[line]
	if offset < start {
		offset = start
	}
	if offset > end {
		offset = end
	}
	utf16 := 0
	for _, r := range s.runes[start:offset] {
		utf16 += utf16RuneLen(r)
	}
	return LSPPosition{Line: line, Character: utf16}
}

func (s *sourceIndex) lspToOffset(pos LSPPosition) int {
	line := pos.Line
	if line < 0 {
		line = 0
	}
	if line >= len(s.lineStarts) {
		line = len(s.lineStarts) - 1
	}
	start := s.lineStarts[line]
	end := s.lineEnds[line]
	if pos.Character <= 0 {
		return start
	}
	utf16 := 0
	index := start
	for index < end {
		r := s.runes[index]
		if utf16+utf16RuneLen(r) > pos.Character {
			break
		}
		utf16 += utf16RuneLen(r)
		index++
	}
	return index
}

func (s *sourceIndex) internalToLSP(pos shared.Position) LSPPosition {
	line := pos.Line - 1
	if line < 0 {
		return LSPPosition{}
	}
	if line >= len(s.lineStarts) {
		line = len(s.lineStarts) - 1
	}
	column := pos.Column - 1
	if column < 0 {
		column = 0
	}
	start := s.lineStarts[line]
	end := s.lineEnds[line]
	offset := start + column
	if offset > end {
		offset = end
	}
	return s.offsetToLSP(offset)
}

func (s *sourceIndex) internalOffset(pos shared.Position) int {
	line := pos.Line - 1
	if line < 0 {
		return 0
	}
	if line >= len(s.lineStarts) {
		return len(s.runes)
	}
	column := pos.Column - 1
	if column < 0 {
		column = 0
	}
	start := s.lineStarts[line]
	end := s.lineEnds[line]
	offset := start + column
	if offset > end {
		offset = end
	}
	return offset
}

func (s *sourceIndex) rangeAt(pos shared.Position, length int) LSPRange {
	start := s.internalOffset(pos)
	end := start + length
	if end < start {
		end = start
	}
	if end > len(s.runes) {
		end = len(s.runes)
	}
	return LSPRange{Start: s.offsetToLSP(start), End: s.offsetToLSP(end)}
}

func utf16RuneLen(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}
