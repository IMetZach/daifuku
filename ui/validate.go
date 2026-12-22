package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Validator checks one field value. A nil Validator accepts every value.
type Validator func(value string) error

// Required rejects an empty value after trimming space.
func Required() Validator {
	return func(value string) error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("required")
		}
		return nil
	}
}

// Int accepts a base-10 integer in the inclusive range min..max.
// Pass math.MinInt or math.MaxInt for an open bound.
func Int(min, max int) Validator {
	return func(value string) error {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return fmt.Errorf("must be an integer")
		}
		if n < min || n > max {
			return fmt.Errorf("must be between %d and %d", min, max)
		}
		return nil
	}
}

// Float accepts a floating-point number in the inclusive range min..max.
// Pass math.Inf(-1) or math.Inf(1) for an open bound.
func Float(min, max float64) Validator {
	return func(value string) error {
		n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return fmt.Errorf("must be a number")
		}
		if n < min || n > max {
			return fmt.Errorf("must be between %g and %g", min, max)
		}
		return nil
	}
}

// Regexp accepts a value that matches pattern. An invalid pattern
// returns a validator that always fails.
func Regexp(pattern string) Validator {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return func(string) error {
			return fmt.Errorf("invalid pattern")
		}
	}
	return func(value string) error {
		if !re.MatchString(value) {
			return fmt.Errorf("must match %s", pattern)
		}
		return nil
	}
}

// OneOf accepts a value that equals one of values.
func OneOf(values ...string) Validator {
	allowed := append([]string(nil), values...)
	return func(value string) error {
		for _, v := range allowed {
			if value == v {
				return nil
			}
		}
		return fmt.Errorf("must be one of %s", strings.Join(allowed, ", "))
	}
}

// All runs validators in order and returns the first error.
func All(vs ...Validator) Validator {
	copied := append([]Validator(nil), vs...)
	return func(value string) error {
		for _, v := range copied {
			if v == nil {
				continue
			}
			if err := v(value); err != nil {
				return err
			}
		}
		return nil
	}
}

// Any accepts a value that passes at least one validator. An empty
// list accepts every value.
func Any(vs ...Validator) Validator {
	copied := append([]Validator(nil), vs...)
	return func(value string) error {
		if len(copied) == 0 {
			return nil
		}
		var last error
		for _, v := range copied {
			if v == nil {
				return nil
			}
			if err := v(value); err != nil {
				last = err
				continue
			}
			return nil
		}
		if last == nil {
			return fmt.Errorf("invalid")
		}
		return last
	}
}

func runValidate(v Validator, value string) error {
	if v == nil {
		return nil
	}
	return v(value)
}
