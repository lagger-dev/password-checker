// password-checker: оценивает надёжность пароля и подсказывает, что улучшить.
// Пароль читается из ввода, никуда не отправляется и не выводится на экран.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		fmt.Println(`password-checker: проверяет надёжность пароля

  go run .                  ввести пароль и получить оценку
  echo "пароль" | go run .   то же, но без вопроса (удобно для скриптов)

Пароль нигде не сохраняется и не отправляется в сеть.`)
		return
	}

	if isTerminal() {
		fmt.Print("Введи пароль (он будет виден на экране): ")
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		fmt.Fprintln(os.Stderr, "Пароль не введён.")
		os.Exit(1)
	}
	pw := strings.TrimRight(line, "\r\n")
	if pw == "" {
		fmt.Fprintln(os.Stderr, "Пароль пустой.")
		os.Exit(1)
	}

	printResult(Analyze(pw))
}

func printResult(r Result) {
	bar := strings.Repeat("█", r.Score/5) + strings.Repeat("░", 20-r.Score/5)
	fmt.Printf("\nОценка: %d/100 (%s)\n", r.Score, r.Label)
	fmt.Printf("[%s]\n", bar)
	fmt.Printf("Длина: %d символов, примерно %.0f бит энтропии\n", r.Length, r.Entropy)

	if len(r.Problems) > 0 {
		fmt.Println("\nЧто плохо:")
		for _, p := range r.Problems {
			fmt.Println("  - " + p)
		}
	}
	if len(r.Tips) > 0 {
		fmt.Println("\nЧто улучшить:")
		for _, t := range r.Tips {
			fmt.Println("  - " + t)
		}
	}
}

// isTerminal показывает, что ввод идёт с клавиатуры, а не из конвейера.
func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
