package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	data := strings.Split(datastring, ",")

	if len(data) != 3 {
		return errors.New("incorrect input data (must be format: '3456,Ходьба,3h00m' )")
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("error in convert func: %w", err)
	}
	if steps <= 0 {
		return errors.New("error in Parse(), steps must be more than 0")
	}
	t.Steps = steps
	t.TrainingType = data[1]

	parseDuration, err := time.ParseDuration(data[2])
	if err != nil {
		return fmt.Errorf("error in parse time: %w", err)
	}
	if parseDuration <= 0 {
		return errors.New("error in Parse(), time must be more than 0h00m")
	}
	t.Duration = parseDuration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}
