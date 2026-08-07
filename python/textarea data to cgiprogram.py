import cgi, cgitb
#creates an instance filedstorage
form = cgi.FieldStorage()
#get data from fields
if form.getvalue('textcontent'):
    text_content = form.getvalue('textcontent')
else:
    text_content = "Not Entered"

print("Content-type:text/html\r\n\r\n")
print('<html>')
print('<head>')
print('<title>textarea 5th cgi program</title>')
print('</head>')
print('<body>')
print('<h2>Entered Text Content  is  %s</h2>'% text_content)
print('</body>')
print('</html>')