defmodule {{module}}Web.AppSpecTest do
  use {{module}}Web.ConnCase, async: true

  test "renders 404 JSON error" do
    assert {{module}}Web.ErrorJSON.render("404.json", %{}) == %{errors: %{detail: "Not Found"}}
  end
end
