package models

type Sample struct {
	Id   int
	Name string
}

// TableName overrides the table name used by User to `profiles`
func (s *Sample) TableName() string {
	return "Sample"
}
