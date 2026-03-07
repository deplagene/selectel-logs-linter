// Package specialchars содержит анализатор для проверки спецсимволов и эмодзи в сообщениях slog.
package specialchars

import (
	"go/ast"
	"unicode"

	"github.com/deplagene/selectel-logs-linter/internal/logcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	// Имя анализатора, под которым он отображается в инструментах.
	Name: "specialchars",
	// Короткое описание назначения анализатора.
	Doc: "checks that slog message does not contain special symbols or emoji",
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

		// Шаг 3: проверяем, что сообщение не содержит спецсимволы и эмодзи.
		if hasSpecialOrEmoji(msg) {
			// Позицию ставим на выражение сообщения, чтобы подсветка была точной.
			pass.Reportf(msgExpr.Pos(), "сообщение лога не должно содержать спецсимволы или эмодзи")
		}
	})

	return nil, nil
}

func hasSpecialOrEmoji(s string) bool {
	// Разрешаем только буквы, цифры и пробелы.
	// Любой другой символ (пунктуация, emoji и т.д.) считаем нарушением правила.
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			continue
		}
		return true
	}
	return false
}
