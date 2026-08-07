print ("Content-type:text/html\r\n\r\n")
import cgi,os
import cgitb
cgitb.enable()
import os,sys
try:#wondows need stdio set for binary mode
    import msvcrt
    msvcrt.setmode (0, os.O_BINARY)
    msvcrt.setmode (1, os.O_BINARY)
except ImportError:
    pass

form = cgi.FieldStorage()
#A nested fieldstorage instance
fileitem = form['filename']

print ("----")
print ("filename", fileitem.filename)
print( "file", fileitem.file)
print ("----")

#test if the file ws upoaded
if fileitem.filename:
    # strip leading path from file name to avoid directory traversal attacks
    fn = os.path.basename(fileitem.filename)

    open(fn, 'wb').write(filename.file.read(250000))
    message = 'The file "' + fn + '" was uploaded successfully'
else:
    message += 'No file was uploaded'

print( """
<html><body>
<p>%s</p>
</body></html>
""" % (message,))