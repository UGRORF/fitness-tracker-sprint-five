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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	datas := strings.Split(datastring, ",")
	if len(datas) != 2 {
		return errors.New("invalid training data")
	}

	steps, err := strconv.Atoi(datas[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps must be a positive integer")
	}

	durationTraining, err := time.ParseDuration(datas[1])
	if err != nil {
		return err
	}
	if durationTraining.Seconds() <= 0 {
		return errors.New("duration must be a positive duration")
	}

	ds.Steps = steps
	ds.Duration = durationTraining

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalory, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n", ds.Steps, distance, spentCalory)
	return result, nil
}
