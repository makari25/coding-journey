try:
   fh = open("testfile", "r")
   fh.write("This is my test file!!")
except IOError:
   print("Error: can\'t find the file or read data")
else:
   print("written content in the file succesfully")