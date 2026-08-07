import time

# Current time as a struct_time (time tuple)
print("time tuple")
localtime = time.localtime()
print("Local current time:", localtime)

# Formatted current time
print()
formatted_time = time.asctime(time.localtime())
print("Formatted current time:", formatted_time)

# Display asctime directly
t = time.localtime()
print("asctime:", time.asctime(t))

# Measure process time (CPU time)
t0 = time.process_time()  # modern alternative to time.clock()
time.sleep(2.5)  # suspends the activity for 2.5 seconds
print(time.process_time() - t0, "seconds process time")

# Measure wall time (real-world time)
t0 = time.time()
time.sleep(2.5)
print(time.time() - t0, "seconds wall time")

# ctime() gives formatted current time
print("ctime:", time.ctime())

# localtime returns a time tuple
print("time.localtime():", time.localtime())

# Converting a tuple to seconds since epoch and back to readable format
t = (2020, 12, 14, 15, 38, 1, 0, 0, -1)  # Corrected tuple: hour=15, weekday=0 (Monday), dst=-1
d = time.mktime(t)
print("asctime(localtime(secs)):", time.asctime(time.localtime(d)))

# Delay and show start/end times
print("Start:", time.ctime())
time.sleep(5)
print("End:", time.ctime())

# Current time in seconds since the epoch
print("time.time(): %f" % time.time())
print(time.localtime(time.time()))
print(time.asctime(time.localtime(time.time())))
