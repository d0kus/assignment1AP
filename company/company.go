package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time [ID: %d] %s - Monthly salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("Part-Time [ID: %d] %s - Hourly rate: %.2f * hours worked: %.2f = Sal: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, exist := c.Employees[id]
	if !exist {
		c.Employees[id] = e
		return nil
	}
	return fmt.Errorf("employee with id %d already exists", id)
}

func (c *Company) ListEmployees() {
	for _, emp := range c.Employees {
		fmt.Println(emp.GetDetails())
	}
}

func Run() {
	company := NewCompany()
	err := company.AddEmployee(1, PartTimeEmployee{ID: 1, Name: "Ban", HourlyRate: 8.0, HoursWorked: 96.0})
	if err != nil {
		return
	}
	err = company.AddEmployee(2, FullTimeEmployee{ID: 2, Name: "Doge", MonthlySalary: 1020.0})
	if err != nil {
		return
	}

	company.ListEmployees()
}
