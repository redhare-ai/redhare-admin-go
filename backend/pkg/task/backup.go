package task

import "fmt"

const (
	BackupTaskType = "backup"
)

// BackupTaskData defines the data structure.
type BackupTaskData struct {
	Name string `json:"name"`
}

// CreateBackupTaskID creates a unique task ID for a backup task based on the lottery details.
// BackupTaskData defines the data structure.

func CreateBackupTaskID(taskId uint32) string {
	return fmt.Sprintf("%s:%d",
		BackupTaskType, taskId,
	)
}
