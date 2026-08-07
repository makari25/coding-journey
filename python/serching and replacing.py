import re

phone = "0-70--787--1454" # This is phone number
# Delete Pyhton comments
num = re.sub(r'#.*$',"", phone)
print ("Phone Num : ", num)

# remove everything other than digits
num = re.sub(r'\D',"", phone)
print ("Phone Num : ", num)

