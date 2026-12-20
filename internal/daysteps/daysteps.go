package daysteps

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/actioninfo"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps хранит данные о прогулке пользователя.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает строку вида «678,0h50m». При ошибке данные не меняются.
func (ds *DaySteps) Parse(datastring string) error {
	fields := strings.Split(datastring, ",")
	if len(fields) != 2 {
		return errors.New("ожидается формат прогулки «шаги,длительность»")
	}

	steps, duration, err := actioninfo.ParseStepsAndDuration(fields[0], fields[1])
	if err != nil {
		return err
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil
}

// ActionInfo формирует отчёт о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	const format = "Количество шагов: %d.\n" +
		"Дистанция составила %.2f км.\n" +
		"Вы сожгли %.2f ккал.\n"
	return fmt.Sprintf(format, ds.Steps, distance, calories), nil
}
