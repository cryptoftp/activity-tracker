package actioninfo

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// DataParser разбирает запись об активности и формирует отчёт по ней.
type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

// ParseStepsAndDuration проверяет общие поля прогулок и тренировок.
func ParseStepsAndDuration(stepsText, durationText string) (int, time.Duration, error) {
	steps, err := strconv.Atoi(stepsText)
	if err != nil {
		return 0, 0, fmt.Errorf("неверное количество шагов: %w", err)
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть положительным")
	}

	duration, err := time.ParseDuration(durationText)
	if err != nil {
		return 0, 0, fmt.Errorf("неверная длительность: %w", err)
	}
	if duration <= 0 {
		return 0, 0, errors.New("длительность должна быть положительной")
	}
	return steps, duration, nil
}

// Info выводит отчёты по корректным записям и записывает ошибки в журнал.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("не удалось разобрать %q: %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("не удалось сформировать отчёт для %q: %v", data, err)
			continue
		}
		fmt.Println(strings.TrimSuffix(info, "\n"))
	}
}
