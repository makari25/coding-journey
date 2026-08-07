for letter in 'python': #first example
    if letter == 'h':
        break
    print ('Current Letter :', letter)
var = 10  #second example
while var > 0:
        print ('Current variable value :', var)
        var = var -1
        if  var == 5:
          break
print("Good Bye!")
id=[1,2,3,4,5] # third example
print(id)
x=int(input('enter a number'))
for i in range(len(id)):
    if x==id[i]:
        break
if i<len(id)-1:
    print(x, 'foumd at position:', i+1)
else:
    print(x, 'not found in list')


 
