str = "this2025" # No space in the str
print (str, "alnum",str.isalnum())
str = "this is string example ... wow"
print (str, "alnum",str.isalnum())

print (str, "alpha",str.isalpha())
str = "NATIONAL AEORONATICS OF SPACE ADMINISTRATION"
print (str, "alpha",str.isalpha())

str = "this is string example ... wow"
print (str, "isdigit",str.isdigit())
str = "123456"; #only digit in this string
print (str, str.isdigit())

str = "this2025"
print (str, "numeric",str.isnumeric())
str = "23443434"; 
print (str, "numeric", str.isnumeric())

str = "THIS IS A STRING EXAMPLE....WOW!!!"
print (str, "upper",str.isupper(), "lower",str.islower())
str = "THIS IS a string example!!!"
print (str, "upper",str.isupper(), "lower",str.islower())
