# Jalankan dari direktori utama FAREL-IPHONE.
PYTHON ?= python
.DEFAULT_GOAL := verify
.PHONY: verify demo-gagal

verify:
	@$(PYTHON) ci/m11.py

demo-gagal:
	@$(PYTHON) ci/m11.py --demo-gagal
