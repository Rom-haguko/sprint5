package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
    return fmt.Errorf("incorrect data")
	}
	
	stepCount, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("Invalid steps format: %w", err)
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("Invalid duration format: %w", err)
	}
	if stepCount <= 0 || duration <= 0{
		return fmt.Errorf("incorrect data")
	}

	ds.Steps = stepCount
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil{
		return "", fmt.Errorf("Invalid WalkingSpentCalories: %w", err)
	}
	
	text := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
	ds.Steps,
	distance,
	cal,
	)
	return text, nil
}
