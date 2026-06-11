package main

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
)

type LR int

const (
	L LR = -1
	R LR = 1
)

func ParseLR(lr rune) (LR, error) {
	switch lr {
	case 'L':
		return L, nil
	case 'R':
		return R, nil
	default:
		return L, fmt.Errorf("ParseLR: failed to parse %s as L or R", lr)
	}
}

type DialState struct {
	DialPos, ZeroCount int
}

func UpdateDial(ds *DialState, lr LR, dist int) {
	ds.DialPos += int(lr) * dist
	ds.DialPos %= 100
	if ds.DialPos == 0 {
		ds.ZeroCount++
	}
}

func Day1Part1() (RunData, error) {
	var runResult = RunData{QuestionDay: 1, QuestionPart: 0}

	input, err := GetInput("/2025/day/1/input")
	if err != nil {
		return runResult, fmt.Errorf("Day1Part1: %v", err)
	}
	br := bytes.NewReader(input)

	dialState := DialState{DialPos: 50}

	var dist int
	var lr LR
	var lrR rune
	for {
		lrR, _, err = br.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return runResult, fmt.Errorf("ReadRune: %v", err)
		}
		_, err = fmt.Fscanln(br, &dist)
		if err == io.EOF {
			break
		}
		if err != nil {
			nb, _ := br.ReadByte()
			return runResult, fmt.Errorf("error parsing input byte %v: %v", nb, err)
		}
		lr, err = ParseLR(lrR)
		if err != nil {
			return runResult, err
		}

		// update state based on parsed input
		UpdateDial(&dialState, lr, dist)
	}
	runResult.Answer = strconv.Itoa(dialState.ZeroCount)

	return runResult, nil
}
