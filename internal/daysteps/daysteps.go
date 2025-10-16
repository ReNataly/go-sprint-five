package daysteps

import (
	"fmt"
	"log"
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

	slices := strings.Split(datastring, ",")
	if len(slices) != 2 {
		return fmt.Errorf("amount of data parseTraining does not match the required:%v", len(slices))
	}

	steps, err := strconv.Atoi(slices[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("steps parseTraining must be greater than zero:%v", steps)
	}

	duration, err := time.ParseDuration(slices[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("time parseTraining must be greater than zero:%v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	var calories float64
	var err error

	calories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, spentenergy.Distance(ds.Steps, ds.Height), calories), nil
}
