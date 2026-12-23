#!/usr/bin/env node
import { runBinary } from "../dist/run.js";

await runBinary("postmovo", process.argv.slice(2));
