# Pathfinder

A command-line train pathfinder that calculates the minimum number of turns to move trains from a start station to an end station across a rail network, respecting single-occupancy station and track constraints.

## Setup

```bash
git clone https://gitea.kood.tech/jcngunner/pathfinder.git
cd pathfinder
```

Requires [Go](https://go.dev/dl/) 1.21 or later.

## Usage

```bash
go run . [network map file] [start station] [end station] [number of trains]
```

### Do you like colors? We do

Just drop a -v flag and your terminal will be BEAUTIFUL! You will also get more info, more clear info actually and will definitely make your day brighter.

```bash
go run . -v [network map file] [start station] [end station] [number of trains]
```

### Arguments

| Argument | Description |
|----------|-------------|
| `network map file` | Path to a `.map` file describing stations and connections |
| `start station` | Name of the departure station |
| `end station` | Name of the destination station |
| `number of trains` | Positive integer — how many trains to move |

### Example

```bash
go run . network.map waterloo st_pancras 4
```

Output:

```
T1-euston T2-victoria
T1-st_pancras T2-st_pancras T3-euston T4-victoria
T3-st_pancras T4-st_pancras
```

Each line represents one turn. `T1-euston` means train 1 moves to station `euston`.

### Network Map Format

```
stations:
waterloo,3,1
victoria,6,7

connections:
waterloo-victoria
victoria-euston
```

- Stations: `name,x,y` (lowercase letters, digits, underscores only)
- Connections: `stationA-stationB` (bidirectional)
- Lines starting with `#` are comments

## Tests

```bash
go test ./... -v
```

## Error Handling

The program exits with an error message on stderr for invalid inputs:

- Incorrect number of arguments
- Missing or invalid network map file
- Start/end station does not exist or they are the same
- No path between start and end stations
- Duplicate stations, connections, or coordinates
- Invalid station names or coordinates
