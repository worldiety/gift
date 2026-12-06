package showcase

import (
	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/ui"
)

func init() {
	register(Demo{Name: "button", Group: "basic", Title: "Button", Summary: "Runs a closure when the user taps, clicks or presses it.", Width: 720, Height: 240}, buttonDemo)
}

func buttonDemo(ctx *gift.Context) gift.View {
	// snippet:begin
	saves := ctx.State("saves", 0)

	// The variants: what a screen is for, what stands beside it, and a
	// link-like action. Their height is the control size alone, so a row of
	// them lines up whatever each one asks of the eye.
	save := ui.Button(ui.Text("Save"), func() { saves.Set(saves.Get() + 1) }).
		Variant(ui.ButtonProminent)
	cancel := ui.Button(ui.Text("Cancel"), func() {}).Variant(ui.ButtonTinted)
	remove := ui.Button(ui.Text("Delete"), func() {}).
		Variant(ui.ButtonProminent).Tint(ui.ColorDanger)
	more := ui.Button(ui.Text("More"), func() {}).Variant(ui.ButtonPlain)

	// An icon alone needs an accessible name; a variant colours it.
	favorite := ui.Button(ui.Icon(outline.Heart), func() {}).
		Variant(ui.ButtonTinted).Frame(ui.ControlRegular.Height(), ui.ControlRegular.Height()).
		Padding(0).Label("Add to favorites")

	// A large button, for the one task of a screen.
	start := ui.Button(ui.HStack(ui.Icon(outline.Download), ui.Text("Download")).Gap(8).Align(geom.Center), func() {}).
		Variant(ui.ButtonProminent).ControlSize(ui.ControlLarge)

	// The face ui.Button has without a variant, and a disabled one.
	plain := ui.Button(ui.Text("Automatic"), func() {}).CornerRadius(10).
		PaddingInsets(geom.Insets{Top: 8, Right: 16, Bottom: 8, Left: 16}).MinHeight(ui.ControlHitTarget)
	disabled := ui.Button(ui.Text("Disabled"), func() {}).Variant(ui.ButtonProminent).Disabled(true)

	return ui.VStack(
		ui.HStack(save, cancel, remove, more, favorite).Gap(12).Align(geom.Center),
		ui.HStack(start, plain, disabled).Gap(12).Align(geom.Center),
	).Gap(16).Align(geom.Center)
	// snippet:end
}
