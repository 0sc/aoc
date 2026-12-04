# frozen_string_literal: true

require "pry"

def day4(input, is_sample: true)
  part_one = 0

  giant_line = ""
  read_input(input) do |line|
    giant_line += line
    rline = recreate(line)
    part_one += rline.size
  end

  part_two = recreate(giant_line).size

  puts "Part1: #{part_one}, Part2: #{part_two}"
end

def recreate(line)
  n = line.size
  (1...n).each do |i|
    seq = "?" * i

    matched = true
    n.times do |j|
      si = j % i

      next if seq[si] == line[j] || line[j] == "?"

      if seq[si] != "?"
        matched = false
        break
      end

      seq[si] = line[j]
    end

    return seq if matched
  end

  line
end
