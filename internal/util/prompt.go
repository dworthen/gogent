package util

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

func Prompt(r *bufio.Reader, label string) (string, error) {
	fmt.Print(label)
	input, err := r.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || input == "") {
		return "", err
	}
	return strings.TrimSpace(input), nil
}
