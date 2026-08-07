ismale = false
istall = false

if ismale or istall 
  puts "you are a tall male"
elsif ismale and !istall
  puts "you are a short male"
  elsif !ismale and istall
  puts "you aretall but not male"
else 
  puts"you are neither tall nor male"
end

def max(num1, num2, num3)
  if num1 >= num2 and num1
    return num1
  elsif num2 >= num1 and num2 >= num3
    return num2
  else
    return num3
  end

  puts max(2,4,6)