#append()method
print ("append() method")
list1 = ['c++', 'Java', 'pyhton']
list1.append('C#')
print("updated list : ", list1)

#count()method
print ("count() method")
alist = [123, 'xyz', 'zara', 'abc', 123]
print(alist)
print ("count for 123 : ", alist.count(123))
print ("count for zara : ", alist.count('zara'))

#extend()method
print ("extend() method")
list1 = ['astrophyisics', 'cosmology', 'neurology']
list2=list(range(5)) #creates list of numbers btn 0-4
print (list1, list2)
list1.extend(list2)
print ("extended list", list1)

#index()method
print ("index() method")
list1 = ['astrophyisics', 'cosmology', 'neurology']
print (list1)
print ('index of cosmology', list1.index('cosmology'))
print ('index of neurology', list1.index('neurology'))

#insert()method
print ("insert() method")
list1 = ['astrophyisics', 'cosmology', 'neurology']
print (list1)
list1.insert(1, 'Biology')
print ('Final list : ', list1)

#pop()method
print ("pop()method")
obj=list1.pop()
print ("popped : ", obj)
print ("list now : ", list1)

#remove()method
print ("remove() method")
list1 = ['astrophyisics', 'cosmology', 'neurology', 'biotechnology']
list1.remove('biotechnology')
print ("list now : ", list1)
list1.remove('cosmology')
print ("list now : ", list1)

#reverse()method
print ("reverse() method")
list1 = ['astrophyisics', 'cosmology', 'neurology', 'biotechnology']
print ("initial list", list1)
list1.reverse()
print ("reverse list now : ", list1)

#sort()method
print ("sort() method")
list1 = ['astrophyisics', 'cosmology', 'neurology', 'biotechnology']
print ("initial list", list1)
list1.sort()
print ("sorted list now : ", list1)