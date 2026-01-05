package simplebar

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

type ProgressBar struct {
	mu        sync.Mutex
	output    io.Writer
	total     int
	current   int
	startTime time.Time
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
		startTime: time.Now(),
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

	totalSlots := int(percent * float64(pb.width))
	if totalSlots > pb.width {
		totalSlots = pb.width
	}

	// determine component counts
	var headCount int
	var fillCount int

	if totalSlots > 0 && totalSlots < pb.width {
		headCount = 1
		fillCount = totalSlots - 1
	} else {
		headCount = 0
		fillCount = totalSlots
	}

	emptyCount := pb.width - fillCount - headCount

	barFill := strings.Repeat(pb.fillChar, fillCount)

	currentHead := ""

	if headCount > 0 {
		currentHead = pb.headChar
	}

	barEmpty := strings.Repeat(pb.emptyChar, emptyCount)

	var eta string
	if pb.current == 0 {
		eta = "..."
	} else {
		elapsed := time.Since(pb.startTime)

		rate := float64(pb.current) / elapsed.Seconds()

		remainingSeconds := float64(pb.total-pb.current) / rate
		remainingDuration := time.Duration(remainingSeconds * float64(time.Second))
		eta = remainingDuration.Round(time.Second).String()
	}

	fmt.Fprintf(pb.output, "\r%s%s%s%s%s %3d%% | ETA: %s",
		pb.prefix,
		barFill,
		currentHead,
		barEmpty,
		pb.suffix,
		int(percent*100),
		eta,
	)
}
