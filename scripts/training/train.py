import platform


def detect_accelerator():
    import torch

    system = platform.system()

    if system == "Darwin":
        if torch.backends.mps.is_available():
            return {
                "accelerator": "mps",
                "devices": 1,
                "backend": "metal",
            }

        raise RuntimeError("Metal acceleration is unavailable.")

    if system == "Linux":
        if torch.cuda.is_available():
            return {
                "accelerator": "gpu",
                "devices": 1,
                "backend": ("rocm" if torch.version.hip else "cuda"),
            }

        return {
            "accelerator": "cpu",
            "devices": 1,
            "backend": "cpu",
        }

    raise RuntimeError(f"Unsupported operating system: {system}")


if __name__ == "__main__":
    raise SystemExit(
        "Training is not implemented: Piper checkpoint recovery and MPS "
        "compatibility must be verified before training can start."
    )
