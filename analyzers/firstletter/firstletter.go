// Package firstletter содержит анализатор для проверки первой буквы в сообщениях slog.
package firstletter

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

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
		msgExpr, ok := slogMsgExpr(pass, call)
		if !ok {
			// Не slog-вызов или нет корректного msg-аргумента — этот узел пропускаем.
			return
		}
		// Шаг 2: извлекаем строковый текст из compile-time констант (включая литералы).
		msg, ok := constString(pass, msgExpr)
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

func msgIndex(method string) (int, bool) {
	// Индекс сообщения зависит от сигнатуры метода slog.
	// Info/Debug/Warn/Error(msg, ...any) -> msg на позиции 0.
	// Log/LogAttrs(ctx, level, msg, ...) -> msg на позиции 2.
	switch method {
	case "Debug", "Info", "Warn", "Error":
		return 0, true
	case "Log", "LogAttrs":
		return 2, true
	default:
		return 0, false
	}
}

func slogMsgExpr(pass *analysis.Pass, call *ast.CallExpr) (ast.Expr, bool) {
	// Интересуют только селекторные вызовы вида x.Info(...), x.Log(...).
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}

	// Проверяем, что метод поддерживается, и что аргументов достаточно.
	idx, ok := msgIndex(sel.Sel.Name)
	if !ok || len(call.Args) <= idx {
		return nil, false
	}

	// Вариант вызова через пакет: slog.Info(...), slog.Log(...).
	// Проверяем, что X — это именно импортированный пакет log/slog.
	if id, ok := sel.X.(*ast.Ident); ok {
		if pkgObj, ok := pass.TypesInfo.Uses[id].(*types.PkgName); ok &&
			pkgObj.Imported().Path() == "log/slog" {
			return call.Args[idx], true
		}
	}

	// Вариант вызова через экземпляр логгера: logger.Info(...), logger.Log(...).
	// Проверяем receiver через type info: он должен быть slog.Logger или *slog.Logger.
	if s := pass.TypesInfo.Selections[sel]; s != nil {
		recv := s.Recv()
		if ptr, ok := recv.(*types.Pointer); ok {
			recv = ptr.Elem()
		}

		// Дополнительно проверяем путь пакета, чтобы не ловить одноименные типы.
		if named, ok := recv.(*types.Named); ok &&
			named.Obj().Pkg() != nil &&
			named.Obj().Pkg().Path() == "log/slog" &&
			named.Obj().Name() == "Logger" {
			return call.Args[idx], true
		}
	}

	return nil, false
}

func constString(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	// Приоритетно берем значение из type-checker: оно покрывает const и const-выражения.
	// Примеры: const msg = "abc"; const m = prefix + "xyz".
	if tv, ok := pass.TypesInfo.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), true
	}

	// Резервный путь для обычных строковых литералов.
	// Нужен для устойчивости, даже если type info неполный.
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}

	// Разбираем строковый литерал.
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return s, true
}
