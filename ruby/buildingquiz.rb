# Define the Question class
class Question
  attr_accessor :prompt, :answer

  def initialize(prompt, answer)
    @prompt = prompt
    @answer = answer
  end
end

# Define the question prompts
p1 = "What color are apples?\n(a) red\n(b) orange\n(c) blue"
p2 = "What color are bananas?\n(a) pink\n(b) green\n(c) yellow"
p3 = "What color are pears?\n(a) ultraviolet\n(b) maroon\n(c) black"

# Create array of Question objects
questions = [
  Question.new(p1, "a"),
  Question.new(p2, "c"),
  Question.new(p3, "b"),
]

# Run the quiz
def run_test(questions)
  score = 0.0
  for question in questions
    puts question.prompt
    answer = gets.chomp()
    if answer.downcase == question.answer
      score += 1
    end
  end

  puts "You got #{score}/#{questions.length} correct!"
end

# Start the test
run_test(questions)
