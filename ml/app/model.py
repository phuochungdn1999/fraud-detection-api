"""Isolation Forest fraud scorer.

Trained at startup on a synthetic distribution of "normal" transactions.
Categorical features (merchant category) are integer-encoded with a stable
hash so the gateway and the model agree on the encoding.
"""
from __future__ import annotations

import hashlib

import numpy as np
from sklearn.ensemble import IsolationForest

NORMAL_HOURS_MEAN = 13.0
NORMAL_HOURS_STD = 4.0
NORMAL_AMOUNT_LOG_MEAN = 3.5  # log10 cents -> ~$30
NORMAL_AMOUNT_LOG_STD = 0.6
NORMAL_DISTANCE_MEAN = 4.0
NORMAL_DISTANCE_STD = 5.0


def encode_merchant(cat: str) -> float:
    h = hashlib.sha256(cat.encode()).digest()
    return int.from_bytes(h[:2], "big") / 65535.0


def synth_features(n: int, rng: np.random.Generator) -> np.ndarray:
    hours = rng.normal(NORMAL_HOURS_MEAN, NORMAL_HOURS_STD, n).clip(0, 23)
    amount_log = rng.normal(NORMAL_AMOUNT_LOG_MEAN, NORMAL_AMOUNT_LOG_STD, n)
    distance = np.abs(rng.normal(NORMAL_DISTANCE_MEAN, NORMAL_DISTANCE_STD, n))
    merchants = rng.uniform(0, 1, n)
    return np.column_stack([hours, amount_log, distance, merchants])


def featurise(amount_cents: int, hour: int, merchant: str, distance_km: float) -> np.ndarray:
    log_amount = np.log10(max(amount_cents, 1))
    return np.array([[hour, log_amount, distance_km, encode_merchant(merchant)]])


class Scorer:
    def __init__(self, *, threshold: float = -0.05, seed: int = 42) -> None:
        self.threshold = threshold
        rng = np.random.default_rng(seed)
        X = synth_features(20_000, rng)
        self.model = IsolationForest(
            n_estimators=200, contamination=0.01, random_state=seed,
        ).fit(X)

    def score(self, amount_cents: int, hour: int, merchant: str, distance_km: float) -> tuple[float, str]:
        x = featurise(amount_cents, hour, merchant, distance_km)
        # Higher = more normal. We invert so higher = more anomalous.
        anomaly = -float(self.model.score_samples(x)[0])
        if anomaly > 0.10:
            decision = "block"
        elif anomaly > self.threshold:
            decision = "review"
        else:
            decision = "approve"
        return anomaly, decision
