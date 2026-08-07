File.open("employees.txt","r") do |file|
  puts file.readline()
  puts file.readchar()
  puts file.readchar()
  puts file.readchar()
end
