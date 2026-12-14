import math


def blink_n_times(stones: list[int], n: int) -> list[int]:
    """Blink the stones n times"""
    memo: dict[int, list[int]] = {0: [1]}

    def blink(stones: list[int]) -> list[int]:
        """Apply the stone rules once, with a cache"""
        new_stones: list[int] = []
        for stone in stones:
            if stone in memo:
                for s in memo[stone]:
                    new_stones.append(s)
                continue
            length = int(math.log10(int(stone))) + 1
            if length % 2 == 0:
                left = int(stone / (10 ** (length // 2)))
                right = int(stone % (10 ** (length // 2)))
                new_stones.append(left)
                new_stones.append(right)
                memo[stone] = [left, right]
            else:
                new_stones.append(stone * 2024)
                memo[stone] = [stone * 2024]
        return new_stones

    for _ in range(n):
        stones = blink(stones)
    return stones


def get_input(file_path: str) -> list[int]:
    """Transform an input like 125 17 0 into a list of integers"""
    with open(file_path, 'r') as file:
        return [int(x) for x in file.readline().split()]


def work(file_path: str) -> int:
    """Count the stones after blinking 25 times"""
    data = get_input(file_path)
    count = 0
    for stone in data:
        new_stones = blink_n_times([stone], 25)
        count += len(new_stones)
    print(f'After blinking 25 times, we have {count} stones')
    return count


def main() -> None:
    """Main function"""
    work("example.txt")


if __name__ == "__main__":
    main()
