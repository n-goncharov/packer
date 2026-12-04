# Packer

## Getting Started

### Prerequisites

- **Go** `1.27.4+`
- **Web browser** with JavaScript enabled (to view generated HTML visualizations)

### Running

```sh
go run cmd/main/main.go
```

## Project Plan
- [x] Refactor the current project architecture and code (specifically, address current TODOs).
  - [x] Layer interfaces and folder/package structure and naming, including provisions for metaheuristics.
  - [x] Implementations.
- [x] Save result data (strips, algo used, FitVal, PackedRects, execution time) of each run.
- [x] Add random input data generation.
- [x] Add the generation of the HTML file with packing visualization next to the result data.
- [x] Add automatic browser window opening to display that HTML.
- [ ] Add a genetic algorithm.
- [ ] Read input (rects and strips parameters from json-file) and configs (algo and its params from yaml-file).
- [ ] Add CLI-flags to run different configs.
- [ ] Add GoDoc for all the written code.
- [ ] Add tests (especially fuzzing).
- [ ] Refactoring!
- [ ] Understand all the details in the code to eliminate cognitive debt.

### Extra:
- [ ] Add a plot showing the objective function's progression (X - GA iteration number, Y - best solution in population).
- [ ] Add a population diversity plot.
- [ ] Add another queue-based heuristics: NFDH, FFDH, BFDH, BL.
- [ ] Add a tree-based heuristic (oriented trees).
- [ ] Add guillotine/non-guillotine cutting methods to generate rectangles (the optimum will be known).
- [ ] Add another metaheuristic (e.g., simulated annealing, ant colony).
