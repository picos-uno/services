#!/bin/bash
# Package demo sites as zip files

cd demo-sites

for dir in */; do
    name="${dir%/}"
    echo "Packaging $name..."
    zip -r "../${name}.zip" "$dir"* -x "*.DS_Store"
done

echo "Demo sites packaged successfully!"
ls -la ../*.zip