
from django.urls import path

from .views import WalletProvisioningView


urlpatterns = [
    path(
        "provision/",
        WalletProvisioningView.as_view(),
        name="wallet-provision",
    ),
]
