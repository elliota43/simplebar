package simplebar

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

type ProgressBar struct {
	mu        sync.Mutex
	output    io.Writer
	total     int
	current   int
	width     int
	fillChar  string
	headChar  string
	emptyChar string
	prefix    string
	suffix    string
}

type Option func(*ProgressBar)

func New(total int, opts ...Option) *ProgressBar {
	pb := &ProgressBar{
		output:    os.Stdout,
		total:     total,
		width:     50,
		fillChar:  "=",
		headChar:  ">",
		emptyChar: "-",
		prefix:    "[",
		suffix:    "]",
	}

	for _, opt := range opts {
		opt(pb)
	}

	return pb
}

func WithWidth(w int) Option {
	return func(pb *ProgressBar) {
		pb.width = w
	}
}

func WithPrefix(s string) Option {
	return func(pb *ProgressBar) {
		pb.prefix = s
	}
}

func WithSuffix(s string) Option {
	return func(pb *ProgressBar) {
		pb.suffix = s
	}
}

func WithFillChar(s string) Option {
	return func(pb *ProgressBar) {
		pb.fillChar = s
	}
}

func WithHeadChar(s string) Option {
	return func(pb *ProgressBar) {
		pb.headChar = s
	}
}

func WithEmptyChar(s string) Option {
	return func(pb *ProgressBar) {
		pb.emptyChar = s
	}
}

func WithOutput(w io.Writer) Option {
	return func(pb *ProgressBar) {
		pb.output = w
	}
}

func WithGraphChars(fill, head, empty string) Option {
	return func(pb *ProgressBar) {
		pb.fillChar = fill
		pb.headChar = head
		pb.emptyChar = empty
	}
}

// Add increments the progress bar by n and updates the display
func (pb *ProgressBar) Add(n int) {
	pb.mu.Lock()
	defer pb.mu.Unlock()

	pb.current += n
	if pb.current > pb.total {
		pb.current = pb.total
	}

	pb.render()
}

func (pb *ProgressBar) Finish() {
	pb.mu.Lock()
	pb.current = pb.total
	pb.render()
	pb.mu.Unlock()
	fmt.Println()
}

// render constructs the string and prints it with \r
func (pb *ProgressBar) render() {
	percent := float64(pb.current) / float64(pb.total)
	filledLen := int(percent * float64(pb.width))

	if filledLen >= pb.width {
		filledLen = pb.width
	}

	barFill := strings.Repeat(pb.fillChar, filledLen)

	currentHead := ""
	if filledLen > 0 && filledLen < pb.width {
		currentHead = pb.headChar
		if len(barFill) > 0 {
			barFill = barFill[:len(barFill)-1]
		}
	} else if filledLen == pb.width {
		currentHead = ""
	}

	barEmpty := strings.Repeat(pb.emptyChar, pb.width-len(barFill)-len(currentHead))

	fmt.Fprintf(pb.output, "\r%s%s%s%s%s %3d%%",
		pb.prefix,
		barFill,
		currentHead,
		barEmpty,
		pb.suffix,
		int(percent*100),
	)
}
