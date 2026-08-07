import re

# Match any character followed by 'o'
print('.o - any character before o')
match = re.search(r'.o', 'Hello World')
if match:
    print('found:', match.group())
else:
    print('not found')

# Match three word characters (letters, digits, or underscore)
print('\\w\\w\\w - three word characters')
match = re.search(r'\w\w\w', 'hello123hello')
if match:
    print('found:', match.group())
else:
    print('not found')

# Match four digits
print('\\d\\d\\d\\d - four digits')
match = re.search(r'\d\d\d\d', 'hello123hello')
if match:
    print('found:', match.group())
else:
    print('not found')

# Match a whitespace character
print('\\s - white space')
match = re.search(r'\s', 'hello world')
if match:
    print('found:', match.group())
else:
    print('not found')

# Match a character followed by 'xyz' at end of string
print('.xyz$ - any char + xyz at end of string')
match = re.search(r'.xyz$', 'hello world')
if match:
    print('found:', match.group())
else:
    print('not found')

# Match 'H' at beginning of string
print('^H. - H at beginning of string')
match = re.search(r'^H.', 'hello world')
if match:
    print('found:', match.group())
else:
    print('not found')  # This is expected
