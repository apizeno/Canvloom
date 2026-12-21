# Canvloom M4.5-C2 Controlled Parametric Blender B01 Assembly Template (Auditable Read-Only Script)
# Security invariants:
#   - Executed ONLY by Canvloom Go Blender Worker with --background --factory-startup.
#   - Accepts ONLY declarative --spec-json and --out-glb inside an isolated temp directory.
#   - NEVER executes model-supplied Python, shell commands, arbitrary paths, or network requests.

import json
import math
import sys
import bpy


def parse_args():
    argv = sys.argv
    if "--" not in argv:
        raise RuntimeError("Missing -- argument separator")
    user_args = argv[argv.index("--") + 1 :]
    spec_path = None
    out_glb = None
    i = 0
    while i < len(user_args):
        if user_args[i] == "--spec-json" and i + 1 < len(user_args):
            spec_path = user_args[i + 1]
            i += 2
        elif user_args[i] == "--out-glb" and i + 1 < len(user_args):
            out_glb = user_args[i + 1]
            i += 2
        else:
            raise RuntimeError(f"Unsupported argument: {user_args[i]}")
    if not spec_path or not out_glb:
        raise RuntimeError("Both --spec-json and --out-glb are required")
    return spec_path, out_glb


def hex_to_linear_rgba(hex_str):
    h = str(hex_str or "#8899aa").lstrip("#")
    if len(h) != 6:
        h = "8899aa"
    r = int(h[0:2], 16) / 255.0
    g = int(h[2:4], 16) / 255.0
    b = int(h[4:6], 16) / 255.0
    return (r ** 2.2, g ** 2.2, b ** 2.2, 1.0)


def make_pbr_material(name, color_hex, metallic, roughness):
    mat = bpy.data.materials.new(name=f"mat_{name}")
    mat.use_nodes = True
    bsdf = mat.node_tree.nodes.get("Principled BSDF")
    if bsdf:
        bsdf.inputs["Base Color"].default_value = hex_to_linear_rgba(color_hex)
        bsdf.inputs["Metallic"].default_value = float(max(0.0, min(1.0, metallic)))
        bsdf.inputs["Roughness"].default_value = float(max(0.05, min(1.0, roughness)))
    return mat


def build_part(part):
    pid = str(part["id"])
    shape = str(part.get("shape", "rounded_box"))
    dims = part.get("dimensions", [1.0, 1.0, 1.0])
    dx, dy, dz = float(dims[0]), float(dims[1]), float(dims[2])
    pos = part.get("basePosition", [0.0, 0.0, 0.0])
    px, py, pz = float(pos[0]), float(pos[1]), float(pos[2])

    if shape in ("cylinder", "lens_stack"):
        bpy.ops.mesh.primitive_cylinder_add(vertices=32, radius=max(0.05, dx * 0.5), depth=max(0.05, dz))
        obj = bpy.context.active_object
        obj.rotation_euler = (math.pi * 0.5, 0.0, 0.0)
        bpy.ops.object.transform_apply(rotation=True)
    else:
        bpy.ops.mesh.primitive_cube_add(size=1.0)
        obj = bpy.context.active_object
        obj.scale = (max(0.05, dx), max(0.05, dy), max(0.05, dz))
        bpy.ops.object.transform_apply(scale=True)

    obj.name = pid
    obj.location = (px, py, pz)
    mat = make_pbr_material(
        pid,
        part.get("colorHex", "#64748b"),
        float(part.get("metallic", 0.5)),
        float(part.get("roughness", 0.35)),
    )
    obj.data.materials.append(mat)
    return obj


def main():
    spec_path, out_glb = parse_args()
    with open(spec_path, "r", encoding="utf-8") as f:
        spec = json.load(f)

    bpy.ops.wm.read_factory_settings(use_empty=True)
    parts = spec.get("parts", [])
    if not isinstance(parts, list) or len(parts) == 0:
        raise RuntimeError("Declarative assembly spec must contain at least one part")

    for part in parts:
        build_part(part)

    bpy.ops.export_scene.gltf(
        filepath=out_glb,
        export_format="GLB",
        export_materials="EXPORT",
        export_yup=True,
    )


if __name__ == "__main__":
    main()
