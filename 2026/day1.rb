# frozen_string_literal: true

require "pry"

def day1(input, is_sample: true)
  if is_sample
    # do sample specific logic
  end

  list = Hash.new(0)
  read_input(input) { |line| list[line] += 1 }

  ids = list.keys.sort { |a, b| list[a] <=> list[b] }

  part_one = ids.last(3).map(&:to_i).reduce(&:*)
  part_two = ids.first(3).map(&:to_i).reduce(&:*)
  puts "Part1: #{part_one}, Part2: #{part_two}"
end
