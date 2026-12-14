
from django.urls import path

from .views import WalletProvisioningView
from .exchange_views import ExchangePreviewView


urlpatterns = [
   

    path(
        "exchange/preview/",
        ExchangePreviewView.as_view(),
        name="exchange-preview",
    ),
    path(
        "provision/",
        WalletProvisioningView.as_view(),
        name="wallet-provision",
    ),
]
