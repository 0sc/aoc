# frozen_string_literal: true

require "pry"

def day3(input, is_sample: true)
  trees = []
  grid = {}

  row = 0
  read_input(input) do |line|
    line.chars.each_index do |col|
      next unless line[col] == "#"

      tree = Tree.new(row, col, (row * line.size) + col)
      grid[[row, col]] = tree
      trees << tree
    end
    row += 1
  end

  part_one = part_one(trees, grid).size
  part_two = part_two(trees, grid).size

  puts "Part1: #{part_one}, Part2: #{part_two}"
end

def part_one(trees, grid)
  found = []

  trees.combination(2) do |a, b|
    next unless a.aligned_with?(b)

    found.concat(a.squares_with(b, grid))
  end

  found.uniq
end

def part_two(trees, grid)
  found = []

  trees.combination(2) do |a, b|
    found.concat(a.squares_with(b, grid))
  end

  found.uniq
end

class Tree
  attr_reader :row, :col, :key

  def initialize(row, col, key)
    @row = row
    @col = col
    @key = key
  end

  def aligned_with?(other)
    row == other.row || col == other.col
  end

  def squares_with(other, grid)
    dr = other.row - row
    dc = other.col - col

    [1, -1].filter_map do |sign| # 🤖🤖🤖
      pr = sign * dc
      pc = -sign * dr

      c = grid[[other.row + pr, other.col + pc]]
      d = grid[[row + pr, col + pc]]
      next if c.nil? || d.nil?

      [key, other.key, c.key, d.key].sort
    end
  end
end
