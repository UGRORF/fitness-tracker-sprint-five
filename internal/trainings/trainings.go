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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	datas := strings.Split(datastring, ",")

	if len(datas) != 3 {
		return errors.New("invalid training data")
	}

	steps, err := strconv.Atoi(datas[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps must be a positive integer")
	}

	trainingType := datas[1]

	durationTraining, err := time.ParseDuration(datas[2])
	if err != nil {
		return err
	}
	if durationTraining.Seconds() <= 0 {
		return errors.New("duration must be a positive duration")
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = durationTraining

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	trainingType := t.TrainingType
	var spentCalory float64
	var err error

	switch trainingType {
	case "Бег":
		spentCalory, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		spentCalory, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	durationInHours := t.Duration.Hours()

	result := fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n", trainingType, durationInHours, distance, avgSpeed, spentCalory)
	return result, nil
}
