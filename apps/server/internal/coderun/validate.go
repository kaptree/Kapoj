package coderun

import (
	"strings"

	"github.com/kaptree/kapoj/apps/server/internal/httpx"
)

const (
	maxCodeBytes  = 65536
	maxInputBytes = 65536
)

// Input is the body of POST /api/problems/:id/runs. Input is accepted as an
// alias for Stdin for compatibility; Stdin wins when both are present.
type Input struct {
	ContestID      int64    `json:"contestId"`
	Language       Language `json:"language"`
	Code           string   `json:"code"`
	Mode           Mode     `json:"mode"`
	Stdin          string   `json:"stdin"`
	Input          string   `json:"input"`
	ExpectedOutput string   `json:"expectedOutput"`
}

// Normalize validates the run payload before any database work. Code is
// preserved byte-for-byte, just like submissions.
func (in Input) Normalize() (Input, error) {
	if in.ContestID < 0 {
		return in, httpx.ErrValidation("contestId 不能为负数")
	}
	if !in.Language.ValidCode() {
		return in, httpx.ErrValidation("语言必须是 c、cpp、python3、java 或 go")
	}
	if strings.TrimSpace(in.Code) == "" {
		return in, httpx.ErrValidation("代码不能为空")
	}
	if len(in.Code) > maxCodeBytes {
		return in, httpx.ErrValidation("代码不能超过 64 KiB")
	}
	if !in.Mode.Valid() {
		return in, httpx.ErrValidation("运行模式必须是 custom 或 sample")
	}
	if in.Stdin == "" && in.Input != "" {
		in.Stdin = in.Input
	}
	in.Input = ""
	if in.Mode == ModeSample {
		in.Stdin = ""
		in.ExpectedOutput = ""
	} else {
		if len(in.Stdin) > maxInputBytes {
			return in, httpx.ErrValidation("标准输入不能超过 64 KiB")
		}
		if len(in.ExpectedOutput) > maxInputBytes {
			return in, httpx.ErrValidation("预期输出不能超过 64 KiB")
		}
	}
	return in, nil
}
