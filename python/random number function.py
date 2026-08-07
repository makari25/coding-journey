#!/usr/bin/pyhton3
import random
#choice() function
print ("random number from range(100) : ",random.choice(range(100)))
list=[1, 2, 3, 5, 9]
print ("random element from list : ", random.choice(list))
str="Fucking Hello  fucking world"

#randrange () function
print ("randrange(1,100, 2) : ", random.randrange(1, 100, 2))
print ("randrange(100) : ", random.randrange(100))

#random () function
# First random function
print ("random() : ", random.random())

# Second random function
print ("random() : ", random.random())

#seed() function
random.seed()
print("random number with default seed", random.random())
random.seed(10)
print("random number with int seed", random.random())
random.seed("fucking hello",2)
print("random number with string seed", random.random())

#shuffle() function
list = [20,30,16,5,3,6,8,0,6,4]
random.shuffle(list)
print("Reshuffled list : ", list)

random.shuffle(list)
print("Reshuffled list : ", list)

#uniform() function
print("Random Float uniform(5, 10) : ", random.uniform(5, 10))

print("Random Float uniform(15, 3) : ", random.uniform(15, 3))
