module Tools
  def self.sayhi(name)
    puts "Hello #{name}"
  end

  def self.saybye(name)
    puts "Bye #{name}"
  end
end

# Call methods using the module name
Tools.sayhi("Mike")
Tools.saybye("Mike")
