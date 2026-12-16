# libbridge

## Table of Contents
- [Description](#description)
- [Installation](#installation)
- [Usage](#usage)
- [Maintainers](#maintainers)
- [Contributing](#contributing)

## Description
This repository provides a robust implementation of the card game Bridge, written in Go, with a C-compatible interface for seamless integration with other systems or applications.

## Installation
```bash
$ git clone https://github.com/klahr/libbridge
$ make
$ sudo make install
$ sudo make uninstall # to uninstall
```

## Usage
Todo.

### State format
```
D E EW 6.97J3.5K6AJ.5A6 J8K7A.5T.82.T287 T54.84AQ.3.KJ493 Q923.K62.Q9T47.Q
A 2NT 3D Pass Pass Pass
T 2C 4C 7C TC
T 4D 6D 8D
```
#### Deal `D`
Describes the deal.
```
D <Dealer> <Vulnerable> <Dealer hand> ...
```
```
D E EW 6.97J3.5K6AJ.5A6 J8K7A.5T.82.T287 T54.84AQ.3.KJ493 Q923.K62.Q9T47.Q
```

#### Action `A`
The auction phase starting on the dealer.
```
A <Bid_1> <Bid_2> ...
```
```
A 2NT 3D Pass Pass Pass
```

#### Trick `T`
Tricks completed.
```
T 2C 4C 7C TC
```
```
T <Card> ...
```

## Maintainers
[~klahr](https://github.com/klahr)

## Contributing
We enthusiastically encourage and welcome contributions.
