import threading
import time
class myThread (threading.Thread):
    def __init__(self, threadID, name, counter):
        threading.Thread.__init__(self)
        self.threadID = threadID
        self.name = name
        self.counter = counter
    def run(self):
        print("Starting "+ self.name)
        #get lock synchronizing threads
        threadLock.acquire()
        print_time(self.name,self.counter,3)
        #free lock to rlease next thread
        threadLock.release()
def print_time(threadName, delay, counter):
    while counter:
        print("%s: %s"%(threadName,time.ctime(time.time())))
        time.sleep(delay)
        counter -=1

threadLock = threading.Lock()
threads = []
#create new threads
thread1 = myThread(1, "Thread-1",2)
thread2 = myThread(2, "Thread-2",2)
#start new threads
thread1.start() 
thread2.start()  
 
threads.append(thread1)  
threads.append(thread2) 

#wait for all threads to complete
for t in threads:
    t.join()
print("Exiting multi threads")