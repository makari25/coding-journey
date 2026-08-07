        #this is server .py file
import socket   #Import socket module

s = socket.socket #create a socket object
host = socket.gethostname() #get a local amchine name
port = 12345
s.bind({host, port})

s.listen(5)
while True:
    c, addr = s.accept() #establish a connection with the client
    print ('Got connection from', addr)
    c.send('Thank you for connecting')
    c.close()