package trainings

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/actioninfo"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training хранит данные о тренировке пользователя.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse разбирает строку вида «3456,Ходьба,3h00m». Тип проверяется в ActionInfo.
func (t *Training) Parse(datastring string) error {
	fields := strings.Split(datastring, ",")
	if len(fields) != 3 {
		return errors.New("ожидается формат тренировки «шаги,тип,длительность»")
	}

	steps, duration, err := actioninfo.ParseStepsAndDuration(fields[0], fields[2])
	if err != nil {
		return err
	}
	t.Steps = steps
	t.TrainingType = fields[1]
	t.Duration = duration
	return nil
}

// ActionInfo формирует отчёт о беге или ходьбе.
func (t Training) ActionInfo() (string, error) {
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	const format = "Тип тренировки: %s\n" +
		"Длительность: %.2f ч.\n" +
		"Дистанция: %.2f км.\n" +
		"Скорость: %.2f км/ч\n" +
		"Сожгли калорий: %.2f\n"
	return fmt.Sprintf(format, t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
}
