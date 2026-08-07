# fibonacci numbers module

def fibo (n):
    result = []
    a, b =0,1
    while b < n:
         result.append(b)
         a, b = b, a+b
    return result
def hello():
     print("hello world")
     return

if __name__=="__main__":
     print(fibo(100))