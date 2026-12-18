package naming

import "unicode"

func ToSnakeCase(str string) string {
	var snakeCase string
	snakeCase += string(unicode.ToLower(rune(str[0])))
	for i := 1; i < len(str); i++ {
		if unicode.IsUpper(rune(str[i])) {
			snakeCase += "_"
		}
		snakeCase += string(unicode.ToLower(rune(str[i])))
	}
	return snakeCase
}

func IsSnakeCase(str string) bool {
	return str == ToSnakeCase(str)
}
