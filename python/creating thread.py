import threading
import time

from threads import print_time
exitFlag =0
class myThread (threading.Thread):
    def __init__(self, threadID, name, counter):
        threading.Thread.__init__(self)
        self.threadID = threadID
        self.name = name
        self.counter = counter
    def run(self):
        print("Starting "+ self.name)
        print_time(self.name,self.counter,5)
        print("Exiting "+ self.name)
def print_time(threadName, delay, counter):
    while counter:
        if exitFlag:
            threadName.exit()

        print("%s: %s"%(threadName,time.ctime(time.time())))
        time.sleep(delay)
        counter -=1
#create new threads
thread1 = myThread(1, "Thread-1",2)
thread2 = myThread(2, "Thread-2",2)
#start new threads
thread1.start() 
thread2.start()  
thread1.join() 
thread2.join() 
print("Exiting multi thread")  