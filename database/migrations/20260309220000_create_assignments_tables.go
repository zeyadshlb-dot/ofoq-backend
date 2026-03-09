package migrations

type M20260309220000CreateAssignmentsTables struct{}

func (m *M20260309220000CreateAssignmentsTables) Up() error {
	return nil
}

func (m *M20260309220000CreateAssignmentsTables) Down() error {
	return nil
}

func (m *M20260309220000CreateAssignmentsTables) Connection() string {
	return ""
}

func (m *M20260309220000CreateAssignmentsTables) Signature() string {
	return "20260309220000_create_assignments_tables"
}
