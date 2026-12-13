package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID %d: %s (full-time), monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID %d: %s (part-time), hourly rate: %.2f, hours worked: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func PrintDemo() error {
	office := NewCompany()
	fullTime := FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 350000}
	partTime := PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 2500, HoursWorked: 32}

	if err := office.AddEmployee(fullTime.ID, fullTime); err != nil {
		return err
	}
	if err := office.AddEmployee(partTime.ID, partTime); err != nil {
		return err
	}

	office.ListEmployees()
	return nil
}
