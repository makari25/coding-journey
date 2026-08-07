import calendar
print (calendar.month(2020,12))
print ("is 2020 a leap year? : ",calendar.isleap(2020))
print ("No of leapdays 1947-2020 : ",calendar.leapdays(1947,2020))
print ("set sunday as the first week day")
calendar.setfirstweekday(6)
print (calendar.month(2020,12))
print ("week day for 3 Dec 2020")
print (calendar.weekday (2020,12,3))