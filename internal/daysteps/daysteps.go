package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	data := strings.Split(datastring, ",")

	if len(data) != 2 {
		return errors.New("incorrect input data (must be format: '3456,3h00m' )")
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("error in convert func: %w", err)
	}

	if steps <= 0 {
		return errors.New("error in Parse(), steps must be more than 0")
	}
	ds.Steps = steps

	parseDuration, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("error in parse time: %w", err)
	}
	if parseDuration <= 0 {
		return errors.New("error in Parse(), time must be more than 0h00m")
	}
	ds.Duration = parseDuration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
