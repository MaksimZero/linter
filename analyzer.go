package myloggerlint

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"
	"fmt"
	"os"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

var LoggingFunctionsMap = map[string]bool{
	// slog package
	"log/slog.Debug": true, "log/slog.Info": true, "log/slog.Warn": true, "log/slog.Error": true,
	"log/slog.DebugContext": true, "log/slog.InfoContext": true, "log/slog.WarnContext": true, "log/slog.ErrorContext": true,
	"log/slog.Log": true, "log/slog.LogAttrs": true,
	"log/slog.Logger.Debug": true, "log/slog.Logger.Info": true, "log/slog.Logger.Warn": true, "log/slog.Logger.Error": true,

	// zap package
	"go.uber.org/zap.Debug": true, "go.uber.org/zap.Info": true, "go.uber.org/zap.Warn": true,
	"go.uber.org/zap.Error": true, "go.uber.org/zap.Panic": true, "go.uber.org/zap.Fatal": true,
	"go.uber.org/zap.Logger.Debug": true, "go.uber.org/zap.Logger.Info": true,
	"go.uber.org/zap.Logger.Warn": true, "go.uber.org/zap.Logger.Error": true,
	"go.uber.org/zap.SugaredLogger.Debugw": true, "go.uber.org/zap.SugaredLogger.Infow": true,
	"go.uber.org/zap.SugaredLogger.Warnw": true, "go.uber.org/zap.SugaredLogger.Errorw": true,
	"go.uber.org/zap.SugaredLogger.Debugf": true, "go.uber.org/zap.SugaredLogger.Infof": true,
	"go.uber.org/zap.SugaredLogger.Warnf": true, "go.uber.org/zap.SugaredLogger.Errorf": true,

	// Standard log package
	"log.Print": true, "log.Printf": true, "log.Println": true,
	"log.Fatal": true, "log.Fatalf": true, "log.Fatalln": true,
	"log.Panic": true, "log.Panicf": true, "log.Panicln": true,
	"log.Logger.Print": true, "log.Logger.Printf": true, "log.Logger.Println": true,
	"log.Logger.Fatal": true, "log.Logger.Fatalf": true, "log.Logger.Fatalln": true,
	"log.Logger.Panic": true, "log.Logger.Panicf": true, "log.Logger.Panicln": true,
}

func Analyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "myloggerlint",
		Doc:      "Logger message linter",
		Run:      run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

func isLoggingCall(pass *analysis.Pass, call *ast.CallExpr) (string, string, bool) {
    callee := typeutil.Callee(pass.TypesInfo, call)
    if callee == nil {
        return "", "", false
    }

    fullName := callee.String()
    if fullName == "" {
        return "", "", false
    }

    fullName = strings.TrimPrefix(fullName, "func ")
    
    if idx := strings.Index(fullName, "("); idx != -1 {
        fullName = fullName[:idx]
    }
    
    fullName = strings.TrimSpace(fullName)

    if !LoggingFunctionsMap[fullName] {
        return "", "", false
    }

    var message string
    if len(call.Args) > 0 {
        if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
            message = strings.Trim(lit.Value, "\"`")
        } else {
            message = "<dynamic>"
        }
    }

    return fullName, message, true
}

func hasSpecialChars(s string) (bool, rune) {
    for _, r := range s {
        if unicode.IsPunct(r) || unicode.IsSymbol(r) {
            return true, r
        }
    }
    return false, 0
}

func isEnglish(s string) (bool, rune) {
	for _, r := range s {
		if unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
			return false, r
		}
	}
	return true, 0
}

func run(pass *analysis.Pass) (interface{}, error) {
	ins := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	sensitivePatterns := []string{
		"password", "pwd", "passwd",
		"secret",
		"token", "api_key", "apikey",
		"authorization",
		"credit", "card", "cvv",
		"ssn", "social",
		"private",
	}

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	ins.Preorder(nodeFilter, func(n ast.Node) {

		call := n.(*ast.CallExpr)

		fullName, message, ok := isLoggingCall(pass, call)
        fmt.Fprintf(os.Stderr, "DEBUG: call at %v, fullName=%q, message=%q, ok=%v\n", 
            pass.Fset.Position(call.Pos()), fullName, message, ok)
		if !ok || message == "<dynamic>" {
			return
		}

		if len(message) > 0 {
			firstChar := message[0]
			if firstChar >= 'A' && firstChar <= 'Z' {
				pass.Reportf(call.Pos(), "log message should start with a lowercase letter %q", message)
				return
			}
		}

		if ok, r := isEnglish(message); !ok {
			pass.Reportf(call.Pos(), "log message contains not English character %q", r)
			return
		}

		if ok, r := hasSpecialChars(message); ok {
			pass.Reportf(call.Pos(), "log message contains special character or emoji: %q", r)
			return
		}

		lowerMsg := strings.ToLower(message)
		for _, pattern := range sensitivePatterns {
			if strings.Contains(lowerMsg, pattern) {
				pass.Reportf(call.Pos(), "log message may contain sensitive data: found %q: %q", pattern, message)
				return
			}
		}
	})

	return nil, nil
}
