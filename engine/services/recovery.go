package services

import "time"

const (
	STORE = iota
	RECORD
)

func MoveToTrash(name string, typeOf int) error {
	return nil
}

func ShowAllTrash(name string, typeOf int) error {
	return nil
}

func ShowTrashByStore(name string) error {
	return nil
}

func RecoverDB() error {
	return nil
}

func RestoreTrash(name string, typeOf int) error {
	return nil
}

func DeleteTrash(name string, typeOf int) error {
	return nil
}

func DeleteTrashByTime(name string, typeOf int, timespan time.Time) error {
	return nil
}

func EmptyTrash() error {
	return nil
}

func MergeConflicts(name string, typeOf int) error {
	return nil
}
