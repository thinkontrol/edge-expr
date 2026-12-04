package edgeexpr

import (
	"fmt"
	"reflect"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
	"github.com/samber/lo"
)

func (c *Cache) Contains(v any, window string) (bool, error) {
	if c == nil {
		return false, nil
	}
	points := c.getPointsInWindow(window)
	if len(points) == 0 {
		return false, nil
	}

	// 使用类型断言检查是否为 float64
	return lo.ContainsBy(points, func(p *Point) bool {
		return reflect.DeepEqual(p.Value, v)
	}), nil
}

func compileLambda(lambda string, sample any) (*vm.Program, error) {
	return expr.Compile(lambda, expr.Env(map[string]any{"x": sample}))
}

func evalLambda(program *vm.Program, env map[string]any, value any) (bool, error) {
	env["x"] = value
	out, err := expr.Run(program, env)
	if err != nil {
		return false, err
	}
	result, ok := out.(bool)
	if !ok {
		return false, fmt.Errorf("out is not a bool")
	}
	return result, nil
}

// lambda: (x) => bool
func (c *Cache) EveryBy(lambda, window string) (bool, error) {
	if c == nil {
		return false, nil
	}
	points, total := c.pointsInWindow(window)
	if len(points) == 0 {
		return false, nil
	}

	// make sure points in windows is complete loaded
	if len(points) >= total {
		return false, nil
	}

	program, err := compileLambda(lambda, points[0].Value)
	if err != nil {
		return false, fmt.Errorf("lambda: %s program with err: %v", lambda, err)
	}
	env := map[string]any{"x": points[0].Value}
	for _, point := range points {
		result, err := evalLambda(program, env, point.Value)
		if err != nil {
			return false, fmt.Errorf("lambda: %s env with err: %v", lambda, err)
		}
		if !result {
			return false, nil
		}
	}
	return true, nil
}

// lambda: (x) => bool
func (c *Cache) SomeBy(lambda, window string) (bool, error) {
	if c == nil {
		return false, nil
	}
	points, _ := c.pointsInWindow(window)
	if len(points) == 0 {
		return false, nil
	}

	program, err := compileLambda(lambda, points[0].Value)
	if err != nil {
		return false, fmt.Errorf("lambda: %s program with err: %v", lambda, err)
	}
	env := map[string]any{"x": points[0].Value}
	for _, point := range points {
		result, err := evalLambda(program, env, point.Value)
		if err != nil {
			return false, fmt.Errorf("lambda: %s env with err: %v", lambda, err)
		}
		if result {
			return true, nil
		}
	}
	return false, nil
}

// lambda: (x) => bool
func (c *Cache) NoneBy(lambda, window string) (bool, error) {
	if c == nil {
		return false, nil
	}
	points, total := c.pointsInWindow(window)
	if len(points) == 0 {
		return false, nil
	}

	// make sure points in windows is complete loaded
	if len(points) >= total {
		return false, nil
	}

	program, err := compileLambda(lambda, points[0].Value)
	if err != nil {
		return false, fmt.Errorf("lambda: %s program with err: %v", lambda, err)
	}
	env := map[string]any{"x": points[0].Value}
	for _, point := range points {
		result, err := evalLambda(program, env, point.Value)
		if err != nil {
			return false, fmt.Errorf("lambda: %s env with err: %v", lambda, err)
		}
		if result {
			return false, nil
		}
	}
	return true, nil
}
