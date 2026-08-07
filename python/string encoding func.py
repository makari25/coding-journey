import base64
Str = "THIS IS A STRING EXAMPLE....WOW!!!"
Str=base64.b64encode(Str.encode('utf-8'))
print ("Encoded String: " , Str)
Str=base64.b64decode(Str.decode('utf-8'))
print ("Decoded String: " ,Str)
