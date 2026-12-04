package edgeexpr

import (
	"encoding/json"
	"fmt"
	"time"
)

// Quality 表示点位的质量等级，对应 OPC UA StatusCode 的 Severity (最高两位)
type Quality int

const (
	QualityGood      Quality = 0 // Good，值可信可用
	QualityUncertain Quality = 1 // Uncertain，值可用但需谨慎
	QualityBad       Quality = 2 // Bad，值不可用
)

func (q Quality) String() string {
	switch q {
	case QualityGood:
		return "Good"
	case QualityUncertain:
		return "Uncertain"
	case QualityBad:
		return "Bad"
	default:
		return "Unknown"
	}
}

func (q Quality) MarshalJSON() ([]byte, error) {
	return json.Marshal(q.String())
}

func (q *Quality) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	switch s {
	case "Good":
		*q = QualityGood
	case "Uncertain":
		*q = QualityUncertain
	case "Bad":
		*q = QualityBad
	default:
		return fmt.Errorf("unknown quality: %s", s)
	}
	return nil
}

func StatusCodeToQuality(statusCode uint32) Quality {
	switch statusCode >> 30 { // 取最高两位 Severity
	case 0:
		return QualityGood
	case 1:
		return QualityUncertain
	case 2:
		return QualityBad
	default: // 3 (Reserved)，按规范视为 Bad
		return QualityBad
	}
}

type Command struct {
	CommandID string         `json:"command_id" mapstructure:"command_id"`
	Command   string         `json:"command" mapstructure:"command"`
	Payload   map[string]any `json:"payload,omitempty" mapstructure:"payload"`
	Timestamp *time.Time     `json:"timestamp,omitempty" mapstructure:"timestamp"`
}

type CommandResponse struct {
	CommandID string         `json:"command_id" mapstructure:"command_id"`
	Message   string         `json:"message,omitempty" mapstructure:"message"`
	Success   bool           `json:"success" mapstructure:"success"`
	Payload   map[string]any `json:"payload,omitempty" mapstructure:"payload"`
	Timestamp *time.Time     `json:"timestamp,omitempty" mapstructure:"timestamp"`
}
