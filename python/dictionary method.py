print ("clear () method")
dict = {'Name' : 'zara', 'Age': 43}
print ("Start Len : %d" % len(dict))
dict.clear
print ("End Len : %d" % len(dict))

print ("copy() method")
dict1 =  {'subjects':['phy', 'chem']}
dict2  =  dict1.copy()
print ("New Dictionary : ",dict2)
dict2 ['subjects'].append('maths')
print("dict1:",dict1)
print("dict2:",dict2)
input()
print ("fromkeys() method")
seq = ('name', 'age', 'sex')
dict = dict.fromkeys(seq)
print ("New Dictionary :", dict)
dict = dict.fromkeys(seq, 10)
print ("New Dictionary : ", dict)

print ("get () method")
dict = {'Name' : 'zara', 'Age': 43}
print (dict)
print ("get('Age') :" ,  dict.get('Age'))
print ("get('sex') :" ,  dict.get('sex'))

print("item() method")
print("k-v pairs :", dict.items())

print ("keys() method")
dict = {'Name': 'Rama', 'Age':7}
print ("list of keys :", dict.keys())

print ("values () method")
dict.setdefault("class", None)
dict.setdefault("Age", 100)
print (dict)

print ("update() method")
dict = {'Name': 'zara', 'Age':45}
dict2 = {'sex':'female'}
print (dict, dict2)
dict.update(dict2)
print ("updated dict : ", dict)