import pymysql

db = pymysql.connect("localhost","root","","TESTDB")
cursor = db.cursor()
sql = "SELECT * FROM EMPLOYEE WHERE INCOME > '%d'" % (20000)
try:
    cursor.execute(sql)
    results = cursor.fetchall()
    for row in results:
         fname = row[0]
    lname = row [1]
    age =  row[2]
    sex = row[3]
    income = row[4]
    print("fname=%s,lname=%s,age=%d,sex=%s,income=%d")

except:
     print("Error: unable to fetch data")
db.close()