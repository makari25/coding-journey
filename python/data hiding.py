class Counter:
   def __init__(self, x):
      self._c=x
      self.__cc = 10
cl = Counter(5)
print (cl._c)
#print (cl.__c)
print (cl._Counter__cc)