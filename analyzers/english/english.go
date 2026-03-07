// Package english содержит анализатор для проверки языка сообщений slog.
package english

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
	Name: "english",
	// Короткое описание назначения анализатора.
	Doc: "checks that slog message contains English letters only",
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

		// Шаг 3: проверяем, что все буквы в сообщении относятся к латинице.
		if !englishOnly(msg) {
			// Позицию ставим на выражение сообщения, чтобы подсветка была точной.
			pass.Reportf(msgExpr.Pos(), "сообщение лога должно быть только на английском языке")
		}
	})

	// Analyzer.Run возвращает результат (не используется) и ошибку выполнения pass.
	return nil, nil
}

func englishOnly(s string) bool {
	// Идем по рунам, чтобы корректно обрабатывать Unicode-символы.
	for _, r := range s {
		// Небуквенные символы (пробелы, цифры, пунктуация) разрешаем.
		if !unicode.IsLetter(r) {
			continue
		}
		// Если встретили букву вне диапазона ASCII-латиницы, сообщение невалидно.
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return false
		}
	}

	return true
}
