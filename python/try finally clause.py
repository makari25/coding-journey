try:
   fh = ("testfile","w")
   try:
      fh.write("This is mmy test file")
   finally:
      print("going to close the file")
      fh.close()
except IOError:
   print("Error: can\'t find the file or read data")