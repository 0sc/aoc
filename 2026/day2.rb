# frozen_string_literal: true

require "pry"

def day2(input, is_sample: true)
  if is_sample
    # do sample specific logic
  end

  # r => 0
  # o => 1
  # y => 2
  # g => 3
  # b => 4
  # v => 5
  list = "roygbv".chars.map.each_with_index { |v, i| [v, i] }.to_h

  program = ""
  read_input(input) do |line|
    program = line
  end

  part_one = part_one(program, list)
  part_two = part_two(program, list)

  puts "Part1: #{part_one}, Part2: #{part_two}"
end

def part_one(program, list)
  pos = 0
  loops = 0
  program.size.times do |i|
    val = list[program[i]]
    loops += 1 if val <= pos
    # puts "moved over by on at: #{i} with val: #{program[i]}" if val <= pos
    pos = val
  end

  (loops * 6) + pos
end

def part_two(program, list)
  chars = program.chars.tally
  prev = "r"
  "rvbgyo".chars.reduce(0) do |ans, chr|
    next ans if chars[chr].nil?

    dist = list[chr] >= list[prev] ? list[chr] - list[prev] : list[chr] + 6 - list[prev]
    ans += dist
    chars[chr] -= 1 unless chr == "r"
    prev = chr
    ans + (chars[chr] * 6)
  end
end
