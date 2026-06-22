package main

import (
"strings"
)

func Jireh(s string)string {
word := strings.Split(s, "\n")

for i := 0; i < len(word); i++ {

word[i] = WordLastN(word[i])
word[i] = BaseConvert(word[i])
word[i] = FixArt(word[i])
word[i] = JoinPunc(word[i])
word[i] = FixQu(word[i])
}
return strings.Join(word, "\n")
} 