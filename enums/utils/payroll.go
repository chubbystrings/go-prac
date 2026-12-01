package utils


import "fmt"


type Payable interface {
	fmt.Stringer
	CalculatePay() float64
}

type SalariedEmployee struct {
	Name string
	AnnualSalary float64
}

func (e SalariedEmployee) CalculatePay() float64 {
	return e.AnnualSalary / 12.0
}

func (e SalariedEmployee) String() string {
	return fmt.Sprintf("Salaried: %s (Annual: $%.2f)", e.Name, e.AnnualSalary)
}

type HourlyEmployee struct {
	Name string
	HourlyRate float64
	HourlyWorked float64
}

func (e HourlyEmployee) CalculatePay() float64 {
	return e.HourlyRate * e.HourlyWorked
}

func (e HourlyEmployee) String() string {
	return fmt.Sprintf("Hourly: %s (Rate: $%.2f/hr, Hours: %.1f)", e.Name, e.HourlyRate, e.HourlyWorked)
}

type CommissionedEmployee struct {
	Name string
	BaseSalary float64
	CommissionRate float64
	SalesAmount float64
}

func (e CommissionedEmployee) CalculatePay() float64 {
	return e.BaseSalary + (e.CommissionRate * e.SalesAmount)
}

func (e CommissionedEmployee) String() string {
	return fmt.Sprintf("Commission: %s (Base: $%.2f, CommRate: %.2f%%, Sales: %.2f)", 
	e.Name, e.BaseSalary, e.CommissionRate, e.SalesAmount)
}

func PrintEmployeeSummary[P fmt.Stringer](employee P) {
	fmt.Printf(" Processing: %s\n", employee)
}

func ProcessPayroll(employees []Payable) {
	fmt.Println("----- Process Payroll ---------")

	totalPayroll := 0.0

	for _, emp := range employees {
		PrintEmployeeSummary(emp)
		pay := emp.CalculatePay()
		fmt.Printf(".  Monthly Pay: $%.2f\n", pay)
		totalPayroll += pay
	}

	fmt.Printf("\nTotal Monthly Payroll: $%.2f\n", totalPayroll)
	fmt.Println("-------------------------------")
}

func RunPayroll() {
	fmt.Println("Welcome to the Payroll Processor")

	salEmp := SalariedEmployee{ Name: "Alice", AnnualSalary:72000.00}
	hrEmp := HourlyEmployee{ Name: "Bob", HourlyRate: 25.00, HourlyWorked: 160.0}
	comEmp := CommissionedEmployee{ Name: "Charlie", BaseSalary: 3000.00, CommissionRate: 0.10, SalesAmount: 15000.00}

	payrollList := []Payable{
		salEmp,
		hrEmp,
		comEmp,
		HourlyEmployee{ Name: "Diana", HourlyRate: 30.00, HourlyWorked: 150.0},
	}

	ProcessPayroll(payrollList)
}