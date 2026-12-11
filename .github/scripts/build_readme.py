import os
import re
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parents[2]

def rewrite_image_paths(content, current_dir):
    # Rewrite standard Markdown images: ![alt](path)
    def md_img_replacer(match):
        alt_text, img_path = match.group(1), match.group(2).strip()
        if img_path.startswith(("http://", "https://", "data:", "/")):
            return match.group(0)
        resolved = (current_dir / img_path).resolve()
        rel_to_root = os.path.relpath(resolved, ROOT_DIR).replace("\\", "/")
        return f"![{alt_text}]({rel_to_root})"

    content = re.sub(r'!\[([^\]]*)\]\(([^)]+)\)', md_img_replacer, content)

    # Rewrite HTML images: <img src="path" ...>
    def html_img_replacer(match):
        prefix, img_path, suffix = match.group(1), match.group(2).strip(), match.group(3)
        if img_path.startswith(("http://", "https://", "data:", "/")):
            return match.group(0)
        resolved = (current_dir / img_path).resolve()
        rel_to_root = os.path.relpath(resolved, ROOT_DIR).replace("\\", "/")
        return f'{prefix}{rel_to_root}{suffix}'

    content = re.sub(r'(<img\s+[^>]*src=["\'])([^"\']+)(["\'][^>]*>)', html_img_replacer, content, flags=re.IGNORECASE)
    return content

def resolve_imports(file_path):
    base_dir = file_path.parent.resolve()
    content = file_path.read_text(encoding="utf-8")
    content = rewrite_image_paths(content, base_dir)
    
    # Matches @import "filename.md"
    pattern = re.compile(r'^@import\s+"([^"]+)"\s*$', re.MULTILINE)
    
    def replacer(match):
        import_path = (base_dir / match.group(1)).resolve()
        if import_path.exists():
            return resolve_imports(import_path)
        return f"<!-- Missing file: {match.group(1)} -->"

    return pattern.sub(replacer, content)

if __name__ == "__main__":
    main_report = ROOT_DIR / "report/main.md"
    compiled_md = resolve_imports(main_report)

    output_path = ROOT_DIR / "README.md"
    output_path.write_text(compiled_md, encoding="utf-8")

    print(f"Successfully generated {output_path}")
