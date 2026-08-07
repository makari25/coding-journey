import pymysql
fname=input("first name")
lname=input("last name")
a=int(input("age"))
s=input("sex")
i=int(int("income"))

db = pymysql.connect("localhost","root","","TESTDB")
cursor = db.cursor()
sql = "INSERT INTO EMPLOYEE(FIRST_NAME,LAST_NAME,AGE,SEX,INCOME)"
sql=sql+"VALUES  ('"+fname+"','"+lname+"','"+str(a)+"','"+s+"','"+str(i)+"')"
try:
    cursor.execute(sql)
    #commit your changes in the db
    db.commit()
except:
    db.rollback() #incase of an error

#disconnect from the server
db.close()