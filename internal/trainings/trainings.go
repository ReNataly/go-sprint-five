package trainings

import (
	"fmt"
	"log"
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

	slices := strings.Split(datastring, ",")
	if len(slices) != 3 {
		return fmt.Errorf("amount of data parseTraining does not match the required:%v", len(slices))
	}

	steps, err := strconv.Atoi(slices[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("steps parseTraining must be greater than zero:%v", steps)
	}

	duration, err := time.ParseDuration(slices[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("time parseTraining must be greater than zero:%v", duration)
	}

	t.Steps = steps
	t.TrainingType = slices[1]
	t.Duration = duration
	return nil

}

func (t Training) ActionInfo() (string, error) {

	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		err = fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Minutes()/60, spentenergy.Distance(t.Steps, t.Height), spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration), calories), nil
}
