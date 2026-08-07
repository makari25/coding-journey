lucky_nums = [4, 8, 15, 16, 23, 42, 65]

begin
  lucky_nums["dogs"]  # This will raise a TypeError
  # num = 10 / 0       # Uncomment to test ZeroDivisionError
rescue ZeroDivisionError
  puts "Division by zero error"
rescue TypeError => e
  puts "Type error: #{e.message}"
end
