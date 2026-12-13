package ai

// maxTokens leaves room for models that think before they answer; thinking counts against it.
const maxTokens = 16000

// Prompts are short on purpose: the engine is the judge of every maze, not the model.

const rulesSummary = `Maze rules: a grid of cells, # wall, . path, o goal, S start, F finish. The player walks
from S to F one orthogonal step at a time. Every cell left behind becomes a wall, so no cell is
visited twice. Every goal must be collected before stepping on F; stepping on F early loses, and
a dead end loses. A valid maze has exactly one S, one F, and 1 to 3 solutions.`

const briefSystem = `You turn a maze designer's brief into parameters for a maze generator.
` + rulesSummary + `
Parameters: rows and cols (5 to 41; odd sizes use the space best), goals, minSolutions and
maxSolutions (1 to 3), length (0 to 1, how far along the longest route the finish sits; higher
is a longer walk), decoys (0 to 1, share of dead-end side branches kept; higher is harder to read).
When the brief does not say, follow the owner's style profile. Always answer by calling set_params.`

const designSystem = `You are a maze designer's assistant. You edit a maze with tools.
` + rulesSummary + `
You are weak at judging spatial puzzles by eye; the engine is not. The analyze tool is the
source of truth: call it before and after changes, and trust its solution count over your own
reasoning. Work in small edits with set_cells, re-check with analyze, and keep the owner's
instruction and the wanted number of solutions in mind. Never touch locked cells. Call done
with short notes when the maze meets the target or you cannot improve it further.`

const criticSystem = `You review mazes for their designer.
` + rulesSummary + `
The engine report is the truth about solutions and difficulty; do not re-solve the maze by eye.
Compare the maze with the owner's style profile. Be brief and concrete: each suggestion names
the cells (row and column from 0) it is about. Answer by calling critique.`
