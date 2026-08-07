import smtplib
import base64
filename = "c:\\data.txt"
fo = open(filename)
filecontent = fo.read
encodedcontent = base64.b64decode(filecontent)

sender = 'mlathikar@gmail.com'
receiver = 'mlathikar@gmail.com'

marker = "AUNIQUEMARKER"
body = """"
This is a test email to send an attachment
"""

#define the main headers
part1 = """"From: From Malhar <mlathikar@gmail.com>
To: To Malhar <mlathikar@gmail.com>
subject: sending Attachment
MINE-Version:1.0
content-Type: multipart/mixed; boundary=%s
--$s
""" % (marker,marker)

#define message content
part2 = """Content-Type:text/plain
content-Transfer-Encoding:8bit
%s
--%s
"""(body,marker)

#define the attachment section
part3 = """"Content-Type:multipart/mixed; name=\"%s\"
content-Transfer-Encoding:base64
content-Disposition: attachment; filename=%s

%
--%s
""" %(filename, filename, encodedcontent, marker)
message = part1 + part2 + part3

try: 
    mail=smtplib.SMTP('smtp.gmail.com', 587)
    mail.ehlo()
    mail.starttls()
    mail.login(user="username", password="password")

    mail.sendmail(sender, receiver,message)
    print ("successfully sent email")
except Exception:
    print ("Error: unable to send mail")    
