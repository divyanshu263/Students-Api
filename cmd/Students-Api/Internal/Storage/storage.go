package storage

import "github.com/divyanshu263/students-api/cmd/Students-Api/Internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
	GetStudents() ([]types.Student, error)

}
