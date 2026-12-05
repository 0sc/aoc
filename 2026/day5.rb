# frozen_string_literal: true

require "pry"

def day5(input, is_sample: true)
  btns = []
  read_input(input) do |line|
    btns = line.split
  end

  part_one = part_one(btns).reduce(:+)
  part_two = part_two(btns).reduce(:+)

  puts "Part1: #{part_one}, Part2: #{part_two}"
end

def part_one(btns)
  seen = { 0 => true }
  queue = [0]

  i = 0
  3.times do
    j = queue.size
    while i < j
      val = queue[i]

      btns.each do |btn|
        nval = apply(btn, val).to_i
        next if seen[nval]

        seen[nval] = true
        queue << nval
      end
      i += 1
    end
  end

  seen.keys
end

def part_two(btns)
  seen = { 0 => true }
  queue = [0]

  until queue.empty?
    val = queue.shift

    btns.each do |btn|
      nval = apply(btn, val).to_i
      next if nval > 9999
      next if seen[nval]

      seen[nval] = true
      queue << nval
    end
  end

  seen.keys
end

def apply(btn, val)
  val = val.to_s
  op = btn[1...-1]

  return val + op if op.size == 1
  return val.to_i.to_s(8) if op == "oct"

  if op == "bksp"
    val = val[...-1]
    return val == "" ? "0" : val
  end

  if op[1...-1] == "->"
    from, to = op.split("->")
    return val.tr(from, to)
  end

  case op[0]
  when "*" then (val.to_i * op[1..].to_i).to_s
  when "/" then (val.to_i / op[1..].to_i).to_s
  else
    panic("unknown operation #{btn}")
  end
end
