package advent2026

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type passwordParameters struct {
	seed          string
	start, length int
}

func parsePasswordParameters(r io.Reader) (passwordParameters, error) {
	var parameters passwordParameters

	var haveSeed, haveStart, haveLength bool

	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		key, value, found := strings.Cut(strings.TrimSpace(scanner.Text()), ":")
		if !found {
			continue
		}

		value = strings.TrimSpace(value)

		var err error

		switch strings.ToLower(strings.TrimSpace(key)) {
		case "seed":
			parameters.seed, haveSeed = value, true
		case "password start":
			parameters.start, err = strconv.Atoi(value)
			haveStart = true
		case "password length":
			parameters.length, err = strconv.Atoi(value)
			haveLength = true
		}

		if err != nil {
			return passwordParameters{}, err
		}
	}

	if err := scanner.Err(); err != nil {
		return passwordParameters{}, err
	}

	if !haveSeed || !haveStart || !haveLength {
		return passwordParameters{}, fmt.Errorf("expected a seed, password start and password length")
	}

	return parameters, nil
}

// extendString runs the string extension algorithm until the string holds at
// least minLength letters. On step N, the N letters starting at the Nth letter
// are copied, reversed, onto the end.
func extendString(seed string, minLength int) ([]byte, error) {
	extended := []byte(seed)

	for step := 1; len(extended) < minLength; step++ {
		first, last := step-1, 2*step-1 // [first, last) is the Nth letter and the N-1 after it

		if last > len(extended) {
			return nil, fmt.Errorf("step %d needs letters %d-%d but the string only has %d", step, first+1, last, len(extended))
		}

		copied := slices.Clone(extended[first:last])
		slices.Reverse(copied)

		extended = append(extended, copied...)
	}

	return extended, nil
}

func GeneratePassword(r io.Reader) (string, error) {
	parameters, err := parsePasswordParameters(r)
	if err != nil {
		return "", err
	}

	if parameters.start < 1 || parameters.length < 0 {
		return "", fmt.Errorf("invalid password range: start %d, length %d", parameters.start, parameters.length)
	}

	end := parameters.start - 1 + parameters.length

	extended, err := extendString(parameters.seed, end)
	if err != nil {
		return "", err
	}

	return string(extended[parameters.start-1 : end]), nil
}

// passwordStartOffset is added to the password start by the updated security
// protocol.
const passwordStartOffset = 100000000000000

// letterAt returns the letter at the given 0-based position of the fully
// extended string without building it.
//
// After step N the string holds len(seed) + N(N+1)/2 letters. A position past
// the end of step N-1's string lands in step N's appended block, where it is
// the reverse of letters [N-1, 2N-1) of that earlier string, so it is a copy of
// an earlier letter; follow that back until it lands in the seed. Each hop
// shrinks the position to roughly its square root, so this takes a few hops.
func letterAt(seed string, position int64) (byte, error) {
	seedLength := int64(len(seed))

	for position >= seedLength {
		// the first step whose resulting string covers position
		step := int64(sort.Search(1<<31, func(n int) bool {
			return seedLength+int64(n)*int64(n+1)/2 > position
		}))

		lengthBefore := seedLength + step*(step-1)/2
		offset := position - lengthBefore

		source := 2*step - 2 - offset // the copied block is reversed

		if source < step-1 || source >= lengthBefore {
			return 0, fmt.Errorf("step %d can't copy letters %d-%d from a string of %d letters", step, step, 2*step-1, lengthBefore)
		}

		position = source
	}

	return seed[position], nil
}

// GeneratePasswordWithOffset is GeneratePassword for the updated security
// protocol, where the password start has passwordStartOffset added to it.
func GeneratePasswordWithOffset(r io.Reader) (string, error) {
	parameters, err := parsePasswordParameters(r)
	if err != nil {
		return "", err
	}

	if parameters.start < 1 || parameters.length < 0 {
		return "", fmt.Errorf("invalid password range: start %d, length %d", parameters.start, parameters.length)
	}

	first := int64(parameters.start) + passwordStartOffset - 1

	password := make([]byte, parameters.length)

	for i := range password {
		password[i], err = letterAt(parameters.seed, first+int64(i))
		if err != nil {
			return "", err
		}
	}

	return string(password), nil
}
