import socket   #Import socket module

s = socket.socket #create a socket object
host = socket.gethostname() #get a local amchine name
port = 12345

s.connect((host, port))
print (s.recv(1024))
s.close