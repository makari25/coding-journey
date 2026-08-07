import pymysql

db = pymysql.connect("localhost","root","","TESTDB")
cursor = db.cursor()
sql = "UPDATE EMPLOYEE SET AGE = AGE + 1 WHERE SEX='M'"
try:
    cursor.execute(sql)
    db.commit()
except:
    print("error")
    db.rollback()
db.close()