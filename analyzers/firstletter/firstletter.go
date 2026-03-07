// Package firstletter содержит анализатор для проверки первой буквы в сообщениях slog.
package firstletter

import (
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/deplagene/selectel-logs-linter/internal/logcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	// Имя анализатора, под которым он отображается в инструментах.
	Name: "firstletter",
	// Короткое описание назначения анализатора.
	Doc: "checks that log message starts with lowercase letter",
	// Required pass: даёт быстрый обход AST через inspector.
	Requires: []*analysis.Analyzer{
		inspect.Analyzer,
	},
	// Основная функция анализа.
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	// Получаем результат работы inspect.Analyzer.
	ins := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// Обходим только узлы вызова функций/методов: это дешевле, чем обходить весь AST.
	ins.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		// Узел гарантированно *ast.CallExpr, так как фильтр выше именно такой.
		call := n.(*ast.CallExpr)

		// Шаг 1: оставляем только вызовы slog и получаем expression, где лежит msg.
		msgExpr, ok := logcheck.SlogMsgExpr(pass, call)
		if !ok {
			// Не slog-вызов или нет корректного msg-аргумента — этот узел пропускаем.
			return
		}
		// Шаг 2: извлекаем строковый текст из compile-time констант (включая литералы).
		msg, ok := logcheck.ConstString(pass, msgExpr)
		if !ok {
			// Сообщение не удалось вычислить статически — пропускаем.
			return
		}
		// Шаг 3: нормализуем строку и проверяем первую руну.
		msg = strings.TrimSpace(msg)
		if msg == "" {
			// Пустое сообщение отдельно не валидируем на "первую букву".
			return
		}

		r, _ := utf8.DecodeRuneInString(msg)
		if r == utf8.RuneError {
			// Некорректная UTF-8 последовательность — пропускаем.
			return
		}

		// Шаг 4: если первая руна не строчная — выдаем диагностику.
		if !unicode.IsLower(r) {
			// Позицию ставим на выражение сообщения, чтобы подсветка была точной.
			pass.Reportf(msgExpr.Pos(), "сообщение лога должно начинаться со строчной буквы")
		}
	})

	// Analyzer.Run возвращает результат (не используется) и ошибку выполнения pass.
	return nil, nil
}
