// Package sensetivedata проверяет, содержит ли slog-сообщение потенциально чувствительные данные.
package sensetivedata

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"

	"github.com/deplagene/selectel-logs-linter/internal/logcheck"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// sensitiveMarkerRe ищет ключевые слова чувствительных данных перед ':' или '='.
// Примеры срабатывания: "password: ", "api_key=", "token: value".
var sensitiveMarkerRe = regexp.MustCompile(`(?i)\b(password|api[_-]?key|token|secret)\b\s*[:=]`)

var Analyzer = &analysis.Analyzer{
	// Имя анализатора, под которым он отображается в инструментах.
	Name: "sensetivedata",
	// Короткое описание назначения анализатора.
	Doc: "checks that slog message does not contain potential sensitive data",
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

		// Шаг 2: проверяем, что в сообщении нет маркеров потенциально чувствительных данных.
		// Проверка поддерживает строковые литералы, const и конкатенации вида "token: " + token.
		if leaksSensitive(pass, msgExpr) {
			// Позицию ставим на выражение сообщения, чтобы подсветка была точной.
			pass.Reportf(msgExpr.Pos(), "сообщение лога не должно содержать потенциально чувствительные данные")
		}
	})

	// Analyzer.Run возвращает результат (не используется) и ошибку выполнения pass.
	return nil, nil
}

func leaksSensitive(pass *analysis.Pass, expr ast.Expr) bool {
	// Разбираем выражение сообщения на статически известные строковые части.
	parts := concatParts(pass, expr)

	// Если в любой части встретился маркер чувствительных данных, считаем это нарушением.
	return slices.ContainsFunc(parts, sensitiveMarkerRe.MatchString)
}

func concatParts(pass *analysis.Pass, expr ast.Expr) []string {
	// Случай 1: выражение целиком вычисляется в строковую константу.
	// Сюда попадают string literal и compile-time const.
	if s, ok := logcheck.ConstString(pass, expr); ok {
		return []string{s}
	}

	// Случай 2: конкатенация строк через '+'.
	b, ok := expr.(*ast.BinaryExpr)
	if !ok || b.Op != token.ADD {
		// Случай 3: динамическое выражение (переменная, вызов функции и т.д.).
		// Строковую часть отсюда извлечь нельзя, возвращаем пустой список.
		return nil
	}

	// Рекурсивно собираем строковые части слева и справа.
	left := concatParts(pass, b.X)
	right := concatParts(pass, b.Y)
	return append(left, right...)
}
