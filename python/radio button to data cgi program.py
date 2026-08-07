import cgi, cgitb
#creates an instance filedstorage
form = cgi.FieldStorage()
#get data from fields
if form.getvalue('subject'):
    subject = form.getvalue('subject')
else:
    subject = "Not set"

print("Content-type:text/html\r\n\r\n")
print('<html>')
print('<head>')
print('<title>radio 4th cgi program</title>')
print('</head>')
print('<body>')
print('<h2>Selected subject  is  %s</h2>'% subject)
print('</body>')
print('</html>')