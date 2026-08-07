discount=0
amount=int(input("enter amount"))
if amount>1000:
    discount=amount*0.10
elif amount>500:
    discount=amount*0.08
else:
    discount=amount*0.05
print ('Discount=',discount)
print ('Net amount=',amount-discount)
