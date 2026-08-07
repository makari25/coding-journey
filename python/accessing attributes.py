class Employee:
       'Common base class for all employees'
       empCount = 0

       def __init__(self, name, salary):
              self.name = name
              self.salary = salary
              Employee.empCount += 1

              def displayCount():
                     print ("Total number of Employees %d" % Employee.empCount)

              def displayEmployee(self):
                     print ("Name : ", self.name, ", Salary: ", self.salary )
"This would create first object of employees class"
emp1 = Employee("Zara",2000)
"This would create second object of employees class"
emp2 = Employee("Manni",5000)
print ("Employee.__doc__:", Employee.__doc__)
print ("Employee.__name__:", Employee.__name__)
print ("Employee.__module__:", Employee.__module__)
print ("Employee.__base__:", Employee.__base__)
print ("Employee.__dict__:", Employee.__dict__)
