package tests

import (
	"strings"
)

// Sample user input
func mimicOsArgs(params string) []string {
	var input string
	if params == "" {
		input = "./myprogram"
	} else {
		input = "./myprogram " + params
	}
	args := make([]string, 0)
	args = append(args, strings.Split(input, " ")...)
	return args
}
