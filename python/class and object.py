class Employee:
    'Common base class for all employees'
    empCount = 0

    def __init__(self, name, salary):
        self.name = name
        self.salary = salary
        Employee.empCount += 1

    def displayCount(self):
        print("Total number of Employees: %d" % Employee.empCount)

    def displayEmployee(self):
        print("Name:", self.name, ", Salary:", self.salary)


# Creating first employee object
emp1 = Employee("Zara", 2000)

# Creating second employee object
emp2 = Employee("Manni", 5000)

# Displaying employee details
emp1.displayEmployee()
emp2.displayEmployee()

# Displaying total number of employees
print("Total Employees: %d" % Employee.empCount)

# Calling displayCount() using class or any object
emp1.displayCount()  # or Employee.displayCount(emp1)
