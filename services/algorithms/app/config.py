"""Service configuration via environment variables."""

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Runtime settings for the algorithms service."""

    service_name: str = "nenav-algorithms"
    version: str = "0.1.0"
    default_max_radius_km: float = 15.0
    algorithm_version: str = "v1-deterministic-weighted"

    model_config = SettingsConfigDict(env_prefix="NENAV_ALGO_")


settings = Settings()
