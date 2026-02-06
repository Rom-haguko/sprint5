package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3{
		return fmt.Errorf("incorrect data")
	}
	stepCount, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("Invalid steps format: %w", err)
	}
	duration, err := time.ParseDuration(parts[2])
	if err != nil{
		return fmt.Errorf("Invalid duration format: %w", err)
	}
	if stepCount <= 0 || duration <= 0 { 
		return fmt.Errorf("incorrect data") 
	}


	t.Steps = stepCount
	t.TrainingType = parts[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var (
		cal float64
		err error
	)
	if t.TrainingType == "Бег"{
		cal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil{
			return "", fmt.Errorf("Invalid RunningSpentCalories: %w", err)
		}
	} else if t.TrainingType == "Ходьба"{
		cal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil{
			return "", fmt.Errorf("Invalid WalkingSpentCalories: %w", err)
		}
	} else {
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	text := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
	t.TrainingType,
	t.Duration.Hours(),
	distance,
	meanSpeed,
	cal,
	)
	return text, nil
}
