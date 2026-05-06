#!/bin/zsh
git add .
git commit -m "Done"
git push origin main


git tag v0.1.0
git push origin v0.1.0