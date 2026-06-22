package main

import (
	"regexp"
	"strconv"
	"strings"
)

func WordLastN(s string) string {
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if strings.HasPrefix(word[i], "(") && !strings.HasSuffix(word[i], ")") {
			mod := word[i] + word[i+1]
			mod = strings.Trim(mod, "()")
			modify := strings.Split(mod, ",")
			com := modify[0]
			n, _ := strconv.Atoi(modify[1])
			for j := i - n; j <= i; j++ {
				switch com {
				case "up":
					word[j] = strings.ToUpper(word[j])

				case "low":
					word[j] = strings.ToLower(word[j])

				case "cap":
					word[j] = strings.Title(strings.ToLower(word[j]))
				}
			}
			word = append(word[:i], word[i+2:]...)
			i--
		}

		if word[i] == "(up)" && i > 0 {
			word[i-1] = strings.ToUpper(word[i-1])
			word = append(word[:i], word[i+1:]...)
			i--
		}
		if word[i] == "(low)" && i > 0 {
			word[i-1] = strings.ToLower(word[i-1])
			word = append(word[:i], word[i+1:]...)
			i--
		}
		if word[i] == "(cap)" && i > 0 {
			word[i-1] = strings.Title(strings.ToLower(word[i-1]))
			word = append(word[:i], word[i+1:]...)
			i--
		}
	}
	return strings.Join(word, " ")
}

func BaseConvert(s string) string {
	word := strings.Fields(s)
	for i := 0; i < len(word); i++ {
		if word[i] == "(hex)" || word[i] == "(bin)" {
			switch word[i] {
			case "(hex)":
				dec, err := strconv.ParseInt(word[i-1], 16, 64)
				if err != nil {
					continue
				}
				word[i-1] = strconv.FormatInt(dec, 10)

			case "(bin)":
				dec, err := strconv.ParseInt(word[i-1], 2, 64)
				if err != nil {
					continue
				}
				word[i-1] = strconv.FormatInt(dec, 10)
			}
			word = append(word[:i], word[i+1:]...)
		}
	}
	return strings.Join(word, " ")
}

func FixArt(s string) string {
	re := regexp.MustCompile(`\ban\s+([^aeiouAEIOU\s])`)
	s = re.ReplaceAllString(s, "a $1")

	re1 := regexp.MustCompile(`\ba\s+[^a-zA-Z]*([aeiouAEIOU])`)
	s = re1.ReplaceAllString(s, "an $1")

	return s
}

func JoinPunc(s string) string {
	reS := regexp.MustCompile(`\s+`)
	s = reS.ReplaceAllString(s, " ")

	reB := regexp.MustCompile(`\s+([!?:;,.])`)
	s = reB.ReplaceAllString(s, "$1")

	reA := regexp.MustCompile(`([!?:;,.])([^\s!?:;',".]\w*)`)
	s = reA.ReplaceAllString(s, "$1 $2")

	return strings.TrimSpace(s)
}

func FixQu(s string) string {
	re := regexp.MustCompile(`'\s+(.*?)\s+'`)
	s = re.ReplaceAllString(s, "'$1'")

	r := regexp.MustCompile(`"\s+(.*?)\s+"`)
	s = r.ReplaceAllString(s, `"$1"`)

	return s
}
