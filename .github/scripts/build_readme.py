import re
from pathlib import Path

def resolve_imports(file_path):
    base_dir = file_path.parent
    content = file_path.read_text(encoding="utf-8")
    
    # Matches @import "filename.md"
    pattern = re.compile(r'^@import\s+"([^"]+)"\s*$', re.MULTILINE)
    
    def replacer(match):
        import_path = (base_dir / match.group(1)).resolve()
        if import_path.exists():
            return resolve_imports(import_path)
        return f"<!-- Missing file: {match.group(1)} -->"

    return pattern.sub(replacer, content)

if __name__ == "__main__":
    main_report = Path("report/main.md")
    compiled_md = resolve_imports(main_report)
    Path("README.md").write_text(compiled_md, encoding="utf-8")