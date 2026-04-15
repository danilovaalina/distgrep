package grep

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
)

type matcher interface {
	Match(line string) bool
}

type substringMatcher struct {
	pattern    string
	ignoreCase bool
}

func (m *substringMatcher) Match(line string) bool {
	if m.ignoreCase {
		return strings.Contains(strings.ToLower(line), strings.ToLower(m.pattern))
	}
	return strings.Contains(line, m.pattern)
}

type regexMatcher struct {
	re *regexp.Regexp
}

func (m *regexMatcher) Match(line string) bool {
	return m.re.MatchString(line)
}

func createMatcher(opts *Options) (matcher, error) {
	if opts.Fixed {
		return &substringMatcher{pattern: opts.Pattern, ignoreCase: opts.IgnoreCase}, nil
	}
	pattern := opts.Pattern
	if opts.IgnoreCase {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern %q: %w", opts.Pattern, err)
	}
	return &regexMatcher{re: re}, nil
}

// Result представляет одну найденную строку или строку контекста
type Result struct {
	Line    string
	LineNum int
	IsMatch bool // true если это совпадение, false если это строка контекста (-A/-B)
}

// Options представляет все флаги и аргументы утилиты.
type Options struct {
	After      int
	Before     int
	Count      bool
	IgnoreCase bool
	Invert     bool
	Fixed      bool
	LineNum    bool
	Pattern    string
	Filename   string
}

// Core - основной движок поиска
type Core struct {
	opts    *Options
	matcher matcher
}

func NewCore(opts *Options) (*Core, error) {
	m, err := createMatcher(opts)
	if err != nil {
		return nil, err
	}
	return &Core{opts: opts, matcher: m}, nil
}

func (c *Core) Execute(ctx context.Context, r io.Reader, results chan<- Result) error {
	defer close(results)
	scanner := bufio.NewScanner(r)

	// Если нужен контекст (-A, -B)
	if c.opts.After > 0 || c.opts.Before > 0 {
		return c.runWithContextStream(ctx, scanner, results)
	}

	// Если контекст не нужен (обычный поиск или -c)
	return c.runSimpleStream(ctx, scanner, results)
}

// runSimpleStream обрабатывает данные без хранения контекста
func (c *Core) runSimpleStream(ctx context.Context, scanner *bufio.Scanner, results chan<- Result) error {
	count := 0
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			line := scanner.Text()
			if c.isMatch(line) {
				if c.opts.Count {
					count++
				} else {
					results <- Result{Line: line, LineNum: lineNum, IsMatch: true}
				}
			}
		}
	}

	if c.opts.Count {
		results <- Result{Line: fmt.Sprintf("%d", count), IsMatch: true}
	}
	return scanner.Err()
}

// runWithContextStream реализует логику "скользящего окна" для контекста
func (c *Core) runWithContextStream(ctx context.Context, scanner *bufio.Scanner, results chan<- Result) error {
	var beforeWindow []string
	afterCount := 0
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			line := scanner.Text()
			if c.isMatch(line) {
				// Выводим накопленный буфер "до"
				for i, bLine := range beforeWindow {
					results <- Result{
						Line:    bLine,
						LineNum: lineNum - len(beforeWindow) + i,
						IsMatch: false,
					}
				}
				beforeWindow = nil

				// Выводим само совпадение
				results <- Result{Line: line, LineNum: lineNum, IsMatch: true}
				afterCount = c.opts.After
			} else {
				// Логика вывода строк "после" или накопления "до"
				if afterCount > 0 {
					results <- Result{Line: line, LineNum: lineNum, IsMatch: false}
					afterCount--
				} else if c.opts.Before > 0 {
					beforeWindow = append(beforeWindow, line)
					if len(beforeWindow) > c.opts.Before {
						beforeWindow = beforeWindow[1:]
					}
				}
			}
		}
	}
	return scanner.Err()
}

// Вспомогательный метод для чистоты кода
func (c *Core) isMatch(line string) bool {
	res := c.matcher.Match(line)
	if c.opts.Invert {
		return !res
	}
	return res
}
