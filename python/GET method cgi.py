#http://www.test.com/cgi-bin/hello_get.py?key1=value1&key2=value2
import cgi, cgitb
form = cgi.FieldStorage()
first_name = form.getvalue('first_name')
last_name = form.getvalue('last_name')
print("Content-type:text/html\r\n\r\n")
print('<html>')
print('<head>')
print('<title>Hello - second CGI program</title>')
print('</head>')
print('<body>')
print('<h2>Hello %s %s</h2>' % (first_name, last_name))
print('</body>')
print('</html>')