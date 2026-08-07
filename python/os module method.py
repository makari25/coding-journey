import os, sys

#open a file
fd = os.open("fl.txt", os.O_RDWR|os.O_CREAT)

line="test this is"
b=str.encode(line)
ret=os.write(fd, b)
print ("the number of bytes is written:", ret )

os.close( fd)

print ("closed the file succesfully!!")
input()

#open a file
fd = os.open("fl.txt", os.O_RDWR)

#reading a file
ret = os.read(fd,12)
print (ret.decode())

#closing  opened file
os.close(fd)
print ("closed the file successfully")